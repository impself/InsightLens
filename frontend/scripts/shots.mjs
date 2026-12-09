// 渲染取证脚本：对 vite dev server 上的 mock 页面截取核心闭环的桌面与手机视口。
// 用法：node scripts/shots.mjs <输出目录> （需先在 frontend 目录启动 bun run dev）
import { chromium } from "playwright";
import { mkdirSync } from "node:fs";
import path from "node:path";

const outDir = process.argv[2] ?? "../.impeccable/review/before";
const target = path.resolve(process.cwd(), outDir);
mkdirSync(target, { recursive: true });

const base = "http://127.0.0.1:5173/index-mock.html";
const browser = await chromium.launch();

async function shoot(name, width, height, drive, fullPage = true, init = null) {
  const page = await browser.newPage({ viewport: { width, height }, deviceScaleFactor: 2 });
  if (init) await page.addInitScript(init);
  await page.goto(base, { waitUntil: "networkidle" });
  await page.evaluate(() => document.fonts.ready);
  await drive(page);
  await page.waitForTimeout(250);
  await page.screenshot({ path: path.join(target, name), fullPage });
  await page.close();
  console.log("shot:", name);
}

// 首页：桌面
await shoot("home-desktop.png", 1440, 900, async (page) => {
  await page.waitForSelector('[data-testid="library-home"]');
});
// 文章页（深入分析）：桌面
await shoot("reader-analysis-desktop.png", 1440, 900, async (page) => {
  await page.waitForSelector('[data-testid="article-item"]');
  await page.click('[data-testid="article-item"]');
  await page.waitForSelector('[data-testid="article-title"]');
});
// 文章页（原文页签）：桌面
await shoot("reader-original-desktop.png", 1440, 900, async (page) => {
  await page.waitForSelector('[data-testid="article-item"]');
  await page.click('[data-testid="article-item"]');
  await page.waitForSelector('[data-testid="tab-original"]');
  await page.click('[data-testid="tab-original"]');
  await page.waitForSelector('[data-testid="article-content"]');
});
// 文章页（历史报告切回阅读卡）：桌面
await shoot("reader-card-desktop.png", 1440, 900, async (page) => {
  await page.waitForSelector('[data-testid="article-item"]');
  await page.click('[data-testid="article-item"]');
  await page.waitForSelector('[data-testid="analysis-history"]');
  await page.selectOption('[data-testid="analysis-history"]', { index: 1 });
  await page.waitForTimeout(200);
});
// 专注阅读模式：桌面
await shoot("reader-focus-desktop.png", 1440, 900, async (page) => {
  await page.waitForSelector('[data-testid="article-item"]');
  await page.click('[data-testid="article-item"]');
  await page.waitForSelector('[data-testid="reader-focus"]');
  await page.click('[data-testid="reader-focus"]');
  await page.waitForTimeout(250);
}, false);
// 空库首页：桌面（init 需在页面脚本执行前注入）
await shoot("home-empty-desktop.png", 1440, 900, async (page) => {
  await page.waitForSelector('[data-testid="library-home"]');
}, true, () => { globalThis.__MOCK_EMPTY_LIST__ = true; });
// 首页与文章页：手机
await shoot("home-mobile.png", 390, 844, async (page) => {
  await page.waitForSelector('[data-testid="library-home"]');
});
await shoot("reader-analysis-mobile.png", 390, 844, async (page) => {
  await page.waitForSelector('.history-toggle');
  await page.click('.history-toggle');
  await page.waitForSelector('[data-testid="article-item"]');
  await page.click('[data-testid="article-item"]');
  await page.waitForSelector('[data-testid="article-title"]');
});

await browser.close();
console.log("done ->", target);
