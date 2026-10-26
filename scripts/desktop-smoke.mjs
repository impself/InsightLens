import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { mkdir, readFile, writeFile } from "node:fs/promises";
import { createRequire } from "node:module";
import path from "node:path";
import { parseArgs } from "node:util";
import { fileURLToPath } from "node:url";

const requireFrontend = createRequire(new URL("../frontend/package.json", import.meta.url));
const { chromium } = requireFrontend("playwright");
const projectDirectory = fileURLToPath(new URL("..", import.meta.url));
const { values } = parseArgs({
  options: {
    endpoint: { type: "string", default: "http://127.0.0.1:9223" },
    phase: { type: "string", default: "initial" },
    "article-url": { type: "string" },
    "expected-title": { type: "string" },
    "report-directory": { type: "string", default: ".work/desktop-smoke" },
    "timeout-ms": { type: "string", default: "90000" },
  },
});

assert.ok(["inspect", "initial", "restart", "close"].includes(values.phase), "phase 必须为 inspect、initial、restart 或 close");
const timeout = Number(values["timeout-ms"]);
assert.ok(Number.isInteger(timeout) && timeout > 0, "timeout-ms 必须为正整数");
const reportDirectory = path.resolve(projectDirectory, values["report-directory"]);
const stateFile = path.join(reportDirectory, "saved-article.json");
const report = { phase: values.phase, startedAt: new Date().toISOString(), checks: [] };

function record(name, details = {}) {
  report.checks.push({ name, ...details });
  process.stdout.write(`${JSON.stringify({ check: name, ...details })}\n`);
}

const browser = await chromium.connectOverCDP(values.endpoint, { timeout: 30000 });
try {
  const pages = browser.contexts().flatMap((context) => context.pages());
  const matchingPages = [];
  for (const candidate of pages) {
    if ((await candidate.title()).includes("InsightLens")) matchingPages.push(candidate);
  }
  assert.equal(matchingPages.length, 1, "CDP 应当连接到一个 InsightLens 页面");
  const page = matchingPages[0];
  page.setDefaultTimeout(timeout);
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));

  await page.waitForFunction(() => typeof window.mygo?.call === "function");
  assert.match(await page.title(), /InsightLens/);
  await page.getByTestId("article-url").waitFor({ state: "visible" });
  record("桌面页面与 Go 接口已就绪", { pageUrl: page.url() });

  if (values.phase === "inspect") {
    report.document = await page.locator("body").innerText();
    record("已读取页面文字与 DOM", { characters: report.document.length });
  }

  if (values.phase === "close") {
    const closed = page.waitForEvent("close");
    await page.evaluate(() => {
      setTimeout(() => window.mygo.window.close(), 0);
    });
    await closed;
    record("已通过 MyGo 请求关闭窗口");
  }

  if (values.phase === "initial") {
    assert.ok(values["article-url"], "initial 验收需要 article-url 参数");
    const articleURL = new URL(values["article-url"]);
    assert.equal(articleURL.hostname, "mp.weixin.qq.com", "验收文章必须为真实微信公众号文章");
    await page.getByTestId("empty-history").waitFor({ state: "visible" });
    assert.equal(await page.getByTestId("article-item").count(), 0, "隔离数据目录应当没有历史文章");
    record("历史记录为空");
    assert.equal((await page.getByTestId("model-status").innerText()).trim(), "AI 尚未配置");

    await page.getByTestId("article-url").fill("https://example.com/article");
    await page.getByTestId("import-article").click();
    await page.getByTestId("import-error").waitFor({ state: "visible" });
    const importError = (await page.getByTestId("import-error").innerText()).trim();
    assert.ok(importError, "非法来源需要明确显示错误");
    assert.equal(await page.getByTestId("article-item").count(), 0, "非法来源不得产生历史文章");
    record("非法文章来源显示错误", { message: importError });

    await page.getByTestId("article-url").fill(articleURL.href);
    await page.getByTestId("import-article").click();
    await page.getByTestId("article-item").first().waitFor({ state: "visible" });
    await page.getByTestId("article-title").waitFor({ state: "visible" });
    const title = (await page.getByTestId("article-title").innerText()).trim();
    assert.ok(title.length > 0, "文章标题应当存在");
    if (values["expected-title"]) assert.ok(title.includes(values["expected-title"]), "文章标题需要匹配真实来源");
    await page.getByTestId("tab-original").click();
    await page.getByTestId("article-content").waitFor({ state: "visible" });
    const content = (await page.getByTestId("article-content").innerText()).trim();
    assert.ok(content.length >= 100, "真实文章正文至少需要包含 100 个字符");
    record("已导入真实公众号文章", { title, contentCharacters: content.length });

    await page.getByTestId("analyze-article").click();
    await page.getByTestId("analysis-error").waitFor({ state: "visible" });
    const analysisError = (await page.getByTestId("analysis-error").innerText()).trim();
    assert.match(analysisError, /BASE_URL|API_KEY|MODEL_NAME/, "模型配置缺项时需要显示具体配置名称");
    record("模型配置缺项显示错误", { message: analysisError });

    await mkdir(reportDirectory, { recursive: true });
    const contentSHA256 = createHash("sha256").update(content).digest("hex");
    await writeFile(stateFile, `${JSON.stringify({ title, articleURL: articleURL.href, contentCharacters: content.length, contentSHA256 }, null, 2)}\n`, "utf8");
  }

  if (values.phase === "restart") {
    const saved = JSON.parse(await readFile(stateFile, "utf8"));
    await page.getByTestId("article-item").first().waitFor({ state: "visible" });
    const article = page.getByTestId("article-item").filter({ hasText: saved.title });
    assert.equal(await article.count(), 1, "重启后应当保留已导入的文章");
    await article.click();
    await page.getByTestId("article-title").waitFor({ state: "visible" });
    assert.equal((await page.getByTestId("article-title").innerText()).trim(), saved.title);
    await page.getByTestId("tab-original").click();
    const content = (await page.getByTestId("article-content").innerText()).trim();
    assert.equal(content.length, saved.contentCharacters, "重启后的正文应当与已保存内容一致");
    const contentSHA256 = createHash("sha256").update(content).digest("hex");
    assert.equal(contentSHA256, saved.contentSHA256, "重启后的正文内容需要与导入时完全一致");
    record("重启后保留文章标题与完整正文", { title: saved.title, contentCharacters: content.length, contentSHA256 });
  }

  assert.deepEqual(errors, [], "页面不得出现未处理的 JavaScript 错误");
  report.status = "passed";
} catch (error) {
  report.status = "failed";
  report.error = error.message;
  throw error;
} finally {
  report.finishedAt = new Date().toISOString();
  await mkdir(reportDirectory, { recursive: true });
  await writeFile(path.join(reportDirectory, `${values.phase}.json`), `${JSON.stringify(report, null, 2)}\n`, "utf8");
  await browser.close();
}
