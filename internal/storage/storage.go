// Package storage 把文章与分析报告持久化到本地 SQLite。
// 文档整体存 JSON（document_json），普通列只服务列表查询与关联校验。
package storage

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"insightlens/internal/domain"

	_ "modernc.org/sqlite"
)

// Store 是 SQLite 存储句柄；单连接串行执行，天然避免并发写冲突。
type Store struct {
	db *sql.DB
}

// Open 确保 directory 存在后打开（或创建）insightlens.db 并初始化表结构。
// modernc 纯 Go 驱动没有文件级锁，SetMaxOpenConns(1) + busy_timeout 规避 SQLITE_BUSY；
// WAL + synchronous=FULL 兼顾读写并发与掉电安全。
func Open(ctx context.Context, directory string) (*Store, error) {
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, fmt.Errorf("创建数据目录失败：%w", err)
	}
	database, err := sql.Open("sqlite", filepath.Join(directory, "insightlens.db"))
	if err != nil {
		return nil, fmt.Errorf("打开文章数据库失败：%w", err)
	}
	database.SetMaxOpenConns(1)
	// articles 以 (source_url, content_hash) 唯一：同链接同内容只存一份；
	// analyses 随文章级联删除，verdict 由 CHECK 约束取值。
	_, err = database.ExecContext(ctx, `
PRAGMA foreign_keys = ON;
PRAGMA journal_mode = WAL;
PRAGMA synchronous = FULL;
PRAGMA busy_timeout = 5000;
CREATE TABLE IF NOT EXISTS articles (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    author TEXT NOT NULL,
    source_url TEXT NOT NULL,
    content_hash TEXT NOT NULL,
    created_at TEXT NOT NULL,
    image_count INTEGER NOT NULL,
    document_json TEXT NOT NULL,
    UNIQUE(source_url, content_hash)
);
CREATE TABLE IF NOT EXISTS analyses (
    id TEXT PRIMARY KEY,
    article_id TEXT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
    created_at TEXT NOT NULL,
    verdict TEXT NOT NULL CHECK(verdict IN ('read', 'skim', 'skip')),
    reason TEXT NOT NULL,
    document_json TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS analyses_article ON analyses(article_id, created_at);
CREATE TABLE IF NOT EXISTS favorites (
    article_id TEXT PRIMARY KEY REFERENCES articles(id) ON DELETE CASCADE,
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS article_classifications (
    article_id TEXT PRIMARY KEY REFERENCES articles(id) ON DELETE CASCADE,
    category TEXT NOT NULL CHECK(category <> ''),
    tags_json TEXT NOT NULL,
    manual INTEGER NOT NULL DEFAULT 0 CHECK(manual IN (0, 1))
);
CREATE TABLE IF NOT EXISTS reading_preferences (
    id INTEGER PRIMARY KEY CHECK(id = 1),
    document_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS reading_feedback (
    article_id TEXT PRIMARY KEY REFERENCES articles(id) ON DELETE CASCADE,
    updated_at TEXT NOT NULL,
    document_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS research_reports (
    id TEXT PRIMARY KEY,
    kind TEXT NOT NULL CHECK(kind IN ('research', 'compare')),
    question TEXT NOT NULL,
    created_at TEXT NOT NULL,
    document_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS article_chat_turns (
    id TEXT PRIMARY KEY,
    article_id TEXT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
    content_hash TEXT NOT NULL,
    created_at TEXT NOT NULL,
    document_json TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS chat_turns_article ON article_chat_turns(article_id, created_at);
CREATE TABLE IF NOT EXISTS article_chat_memories (
    id TEXT PRIMARY KEY,
    article_id TEXT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
    content_hash TEXT NOT NULL,
    source_turn_id TEXT NOT NULL REFERENCES article_chat_turns(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK(kind IN ('note', 'correction', 'mastered')),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    document_json TEXT NOT NULL,
    UNIQUE(article_id, content_hash, source_turn_id, kind)
);
CREATE INDEX IF NOT EXISTS chat_memories_article ON article_chat_memories(article_id, content_hash);
CREATE TABLE IF NOT EXISTS reading_notes (
    id TEXT PRIMARY KEY,
    article_id TEXT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
    content_hash TEXT NOT NULL,
    title TEXT NOT NULL,
    kind TEXT NOT NULL CHECK(kind IN ('note', 'question', 'action')),
    completed INTEGER NOT NULL CHECK(completed IN (0, 1)),
    pinned INTEGER NOT NULL CHECK(pinned IN (0, 1)),
    tags_json TEXT NOT NULL,
    revision INTEGER NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    document_json TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS reading_notes_article ON reading_notes(article_id, updated_at);
CREATE TABLE IF NOT EXISTS article_reading_states (
    article_id TEXT PRIMARY KEY REFERENCES articles(id) ON DELETE CASCADE,
    status TEXT NOT NULL CHECK(status IN ('unread', 'reading', 'read', 'revisit')),
    updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS reader_insights (
    id TEXT PRIMARY KEY,
    created_at TEXT NOT NULL,
    document_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS reading_topics (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    archived INTEGER NOT NULL CHECK(archived IN (0, 1)),
    revision INTEGER NOT NULL,
    updated_at TEXT NOT NULL,
    document_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS topic_articles (
    topic_id TEXT NOT NULL REFERENCES reading_topics(id) ON DELETE CASCADE,
    article_id TEXT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
    PRIMARY KEY(topic_id, article_id)
);
CREATE INDEX IF NOT EXISTS topic_articles_article ON topic_articles(article_id);
CREATE TABLE IF NOT EXISTS topic_notes (
    topic_id TEXT NOT NULL REFERENCES reading_topics(id) ON DELETE CASCADE,
    note_id TEXT NOT NULL REFERENCES reading_notes(id) ON DELETE CASCADE,
    PRIMARY KEY(topic_id, note_id)
);
CREATE INDEX IF NOT EXISTS topic_notes_note ON topic_notes(note_id);
CREATE TABLE IF NOT EXISTS topic_reports (
    id TEXT PRIMARY KEY,
    topic_id TEXT NOT NULL REFERENCES reading_topics(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK(kind IN ('qa', 'novelty')),
    article_id TEXT NOT NULL,
    created_at TEXT NOT NULL,
    document_json TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS topic_reports_topic ON topic_reports(topic_id, created_at);
CREATE TABLE IF NOT EXISTS practice_runs (
    id TEXT PRIMARY KEY,
    note_id TEXT NOT NULL REFERENCES reading_notes(id) ON DELETE CASCADE,
    status TEXT NOT NULL CHECK(status IN ('draft', 'running', 'verified', 'failed')),
    revision INTEGER NOT NULL,
    updated_at TEXT NOT NULL,
    document_json TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS practice_runs_note ON practice_runs(note_id, updated_at);
PRAGMA user_version = 8;
`)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("初始化文章数据库失败：%w", err), database.Close())
	}
	return &Store{db: database}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

// SaveArticle 幂等保存文章：命中 (source_url, content_hash) 唯一键时不重复写入，
// 回查返回已存在记录的 ID，保证重复导入同一版本不产生副本。
func (s *Store) SaveArticle(ctx context.Context, article domain.Article) (string, error) {
	if article.ID == "" || article.Title == "" || article.ContentHash == "" || article.SourceURL == "" {
		return "", fmt.Errorf("文章缺少保存所需的信息")
	}
	encoded, err := json.Marshal(article)
	if err != nil {
		return "", fmt.Errorf("编码文章失败：%w", err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO articles
(id, title, author, source_url, content_hash, created_at, image_count, document_json)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(source_url, content_hash) DO NOTHING`, article.ID, article.Title, article.Author,
		article.SourceURL, article.ContentHash, article.CreatedAt, len(article.Images), string(encoded))
	if err != nil {
		return "", fmt.Errorf("保存文章失败：%w", err)
	}
	var id string
	if err := s.db.QueryRowContext(ctx, "SELECT id FROM articles WHERE source_url = ? AND content_hash = ?", article.SourceURL, article.ContentHash).Scan(&id); err != nil {
		return "", fmt.Errorf("读取文章编号失败：%w", err)
	}
	return id, nil
}

// SaveAnalysis 在事务里先核对文章的 ContentHash 再写入，
// 防止分析结果挂到内容已经变化的文章版本上。
func (s *Store) SaveAnalysis(ctx context.Context, analysis domain.Analysis) error {
	if analysis.ID == "" || analysis.ArticleID == "" || analysis.Markdown == "" || analysis.Reason == "" {
		return fmt.Errorf("分析结果缺少保存所需的信息")
	}
	transaction, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开始保存分析失败：%w", err)
	}
	defer transaction.Rollback()
	var hash string
	if err := transaction.QueryRowContext(ctx, "SELECT content_hash FROM articles WHERE id = ?", analysis.ArticleID).Scan(&hash); err != nil {
		return fmt.Errorf("检查分析对应的文章失败：%w", err)
	}
	if hash != analysis.ContentHash {
		return fmt.Errorf("分析引用的文章内容版本不一致")
	}
	if err := saveClassification(ctx, transaction, analysis.ArticleID, analysis.Classification, false); err != nil {
		return err
	}
	encoded, err := json.Marshal(analysis)
	if err != nil {
		return fmt.Errorf("编码分析结果失败：%w", err)
	}
	_, err = transaction.ExecContext(ctx, `INSERT INTO analyses
(id, article_id, created_at, verdict, reason, document_json) VALUES (?, ?, ?, ?, ?, ?)`,
		analysis.ID, analysis.ArticleID, analysis.CreatedAt, analysis.ReadingVerdict, analysis.Reason, string(encoded))
	if err != nil {
		return fmt.Errorf("保存分析结果失败：%w", err)
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("确认保存分析结果失败：%w", err)
	}
	return nil
}

// Get 返回文章及其全部历史分析，分析按创建时间倒序（最新在前）。
func (s *Store) Get(ctx context.Context, id string) (domain.Entry, error) {
	var encoded string
	var tags string
	entry := domain.Entry{Analyses: []domain.Analysis{}}
	if err := s.db.QueryRowContext(ctx, `SELECT a.document_json, f.article_id IS NOT NULL,
COALESCE(c.category, ''), COALESCE(c.tags_json, '[]')
FROM articles a LEFT JOIN favorites f ON f.article_id = a.id
LEFT JOIN article_classifications c ON c.article_id = a.id
WHERE a.id = ?`, id).Scan(&encoded, &entry.Favorited, &entry.Classification.Category, &tags); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Entry{}, fmt.Errorf("没有找到这篇文章")
		}
		return domain.Entry{}, fmt.Errorf("读取文章失败：%w", err)
	}
	if err := json.Unmarshal([]byte(encoded), &entry.Article); err != nil {
		return domain.Entry{}, fmt.Errorf("读取文章内容失败：%w", err)
	}
	if err := json.Unmarshal([]byte(tags), &entry.Classification.Tags); err != nil {
		return domain.Entry{}, fmt.Errorf("读取文章标签失败：%w", err)
	}
	rows, err := s.db.QueryContext(ctx, "SELECT document_json FROM analyses WHERE article_id = ? ORDER BY created_at DESC, rowid DESC", id)
	if err != nil {
		return domain.Entry{}, fmt.Errorf("读取历史分析失败：%w", err)
	}
	defer rows.Close()
	for rows.Next() {
		if err := rows.Scan(&encoded); err != nil {
			return domain.Entry{}, fmt.Errorf("读取分析记录失败：%w", err)
		}
		var analysis domain.Analysis
		if err := json.Unmarshal([]byte(encoded), &analysis); err != nil {
			return domain.Entry{}, fmt.Errorf("读取分析内容失败：%w", err)
		}
		entry.Analyses = append(entry.Analyses, analysis)
	}
	if err := rows.Err(); err != nil {
		return domain.Entry{}, fmt.Errorf("读取分析记录失败：%w", err)
	}
	if err := rows.Close(); err != nil {
		return domain.Entry{}, fmt.Errorf("关闭分析记录失败：%w", err)
	}
	entry.Feedback, err = s.Feedback(ctx, id)
	if err != nil {
		return domain.Entry{}, err
	}
	return entry, nil
}

// List 按标题、作者和标签查询，空查询返回全部。
// 每行附带最近一次分析的结论（LEFT JOIN 取最新一条）和分析总次数。
func (s *Store) List(ctx context.Context, query string) ([]domain.HistoryItem, error) {
	query = strings.TrimSpace(query)
	rows, err := s.db.QueryContext(ctx, `SELECT a.id, a.title, a.author, a.source_url, a.created_at,
a.image_count, COALESCE(r.verdict, ''), COALESCE(r.reason, ''),
(SELECT COUNT(*) FROM analyses WHERE article_id = a.id), f.article_id IS NOT NULL, COALESCE(f.created_at, ''),
COALESCE(c.category, ''), COALESCE(c.tags_json, '[]')
FROM articles a LEFT JOIN analyses r ON r.id = (
    SELECT id FROM analyses WHERE article_id = a.id ORDER BY created_at DESC, rowid DESC LIMIT 1
)
LEFT JOIN favorites f ON f.article_id = a.id
LEFT JOIN article_classifications c ON c.article_id = a.id
WHERE ? = '' OR instr(lower(a.title), lower(?)) > 0 OR instr(lower(a.author), lower(?)) > 0
OR EXISTS (SELECT 1 FROM json_each(COALESCE(c.tags_json, '[]')) WHERE instr(lower(value), lower(?)) > 0)
ORDER BY a.created_at DESC, a.rowid DESC`, query, query, query, query)
	if err != nil {
		return nil, fmt.Errorf("查询阅读记录失败：%w", err)
	}
	defer rows.Close()
	items := []domain.HistoryItem{}
	for rows.Next() {
		var item domain.HistoryItem
		var tags string
		if err := rows.Scan(&item.ID, &item.Title, &item.Author, &item.SourceURL, &item.CreatedAt,
			&item.ImageCount, &item.ReadingVerdict, &item.Reason, &item.AnalysisCount, &item.Favorited, &item.FavoritedAt,
			&item.Classification.Category, &tags); err != nil {
			return nil, fmt.Errorf("读取阅读记录失败：%w", err)
		}
		if err := json.Unmarshal([]byte(tags), &item.Classification.Tags); err != nil {
			return nil, fmt.Errorf("读取文章标签失败：%w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("查询阅读记录失败：%w", err)
	}
	return items, nil
}

// Delete 删除文章；关联分析由外键级联清除。文章不存在时报错。
func (s *Store) Delete(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM articles WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("删除文章失败：%w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("读取删除结果失败：%w", err)
	}
	if count == 0 {
		return fmt.Errorf("没有找到这篇文章")
	}
	return nil
}
