package library

import (
	"context"
	"log/slog"

	"insightlens/internal/domain"
)

func (l *Library) PracticeRuns(ctx context.Context, noteID string) ([]domain.PracticeRun, error) {
	return l.store.PracticeRuns(ctx, noteID)
}

func (l *Library) SavePracticeRun(ctx context.Context, run domain.PracticeRun) (domain.PracticeRun, error) {
	saved, err := l.store.SavePracticeRun(ctx, run)
	if err == nil {
		slog.Info("实践验证已保存", "run_id", saved.ID, "note_id", saved.NoteID, "status", saved.Status, "revision", saved.Revision)
	}
	return saved, err
}

func (l *Library) DeletePracticeRun(ctx context.Context, id string, revision int) error {
	return l.store.DeletePracticeRun(ctx, id, revision)
}
