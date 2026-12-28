#!/usr/bin/env node
/**
 * MAR documentation synchronizer.
 *
 * Single source of truth:
 *   - version   -> apps/desktop/package.json ("version")
 *   - release   -> docs/CHANGELOG.md (latest "## [x.y.z] - YYYY-MM-DD")
 *   - code size -> this script scans the repository
 *
 * Usage:
 *   node scripts/sync-docs.mjs          # rewrite AUTO blocks in place
 *   node scripts/sync-docs.mjs --check  # verify only; exit 1 when stale
 *
 * The publish script (scripts/publish-github.ps1) runs this automatically
 * before every commit, so documentation can never lag behind an iteration.
 */
import {
  existsSync,
  readFileSync,
  readdirSync,
  statSync,
  writeFileSync,
} from "node:fs";
import { dirname, extname, join, relative, basename } from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = join(dirname(fileURLToPath(import.meta.url)), "..");
const CHECK = process.argv.includes("--check");
const REPO_URL = "https://github.com/JenicoMadigi/MadigiRouter";

// Kernel baseline of this MAR release line. Update when rebasing onto a newer
// AstrLink upstream together with docs/CHANGELOG.md and LICENSING.md.
const KERNEL = { name: "AstrLink", version: "0.3.20", commit: "e617773" };

function fail(message) {
  console.error("sync-docs: " + message);
  process.exit(1);
}

function readText(rel) {
  return readFileSync(join(ROOT, rel), "utf8").replace(/\r\n/g, "\n");
}

// ---------------------------------------------------------------------------
// Version & release metadata
// ---------------------------------------------------------------------------

const pkgPath = join(ROOT, "apps/desktop/package.json");
if (!existsSync(pkgPath)) fail("apps/desktop/package.json not found");
const pkg = JSON.parse(readFileSync(pkgPath, "utf8"));
const version = String(pkg.version || "").trim();
if (!/^\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?$/.test(version)) {
  fail(`invalid version in apps/desktop/package.json: "${version}"`);
}

const changelogPath = join(ROOT, "docs/CHANGELOG.md");
if (!existsSync(changelogPath)) fail("docs/CHANGELOG.md not found");
const changelog = readText("docs/CHANGELOG.md");
const releases = [...changelog.matchAll(/^## \[(\d+\.\d+\.\d+(?:-[^\]]+)?)\]\s*-\s*(\d{4}-\d{2}-\d{2})\s*$/gm)].map(
  (m) => ({ version: m[1], date: m[2] }),
);
if (releases.length === 0) {
  fail("docs/CHANGELOG.md has no released version heading (## [x.y.z] - YYYY-MM-DD)");
}
const latest = releases[0];
if (latest.version !== version) {
  fail(
    `docs/CHANGELOG.md latest release is ${latest.version} but apps/desktop/package.json is ${version}. ` +
      "Add the changelog entry for this version before syncing documentation.",
  );
}

// ---------------------------------------------------------------------------
// Source statistics
// ---------------------------------------------------------------------------

const SKIP_DIRS = new Set([
  ".git",
  "node_modules",
  "target",
  "dist",
  "dist-web",
  ".mygo",
  "build",
  ".venv",
  "__pycache__",
  ".cache",
]);

function walk(dir, onFile) {
  if (!existsSync(dir)) return;
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const full = join(dir, entry.name);
    if (entry.isDirectory()) {
      if (SKIP_DIRS.has(entry.name)) continue;
      walk(full, onFile);
    } else if (entry.isFile()) {
      onFile(full);
    }
  }
}

function isTestFile(path, ext) {
  const name = basename(path);
  if (ext === ".go") return name.endsWith("_test.go");
  if (ext === ".ts" || ext === ".tsx")
    return /\.(test|spec)\.(ts|tsx)$/.test(name) || path.includes(`${join("src", "__tests__")}`) || /[\\/]__tests__[\\/]/.test(path);
  return false;
}

const stats = {
  goSource: 0,
  tsSource: 0,
  rustWorkers: 0,
  tests: 0,
  markdownDocs: 0,
  goInternalPackages: 0,
};

function countLines(full) {
  const text = readFileSync(full, "utf8");
  if (text.length === 0) return 0;
  // Count non-empty trailing newline as not an extra line.
  const lines = text.split("\n");
  return text.endsWith("\n") ? lines.length - 1 : lines.length;
}

function scan(relDir, handler) {
  const base = join(ROOT, relDir);
  walk(base, (full) => {
    // Skip files under any skipped directory segment (walk already prunes).
    handler(full, extname(full).toLowerCase());
  });
}

for (const rel of ["core", "convo", "contracts", "apps/desktop"]) {
  scan(rel, (full, ext) => {
    const relPath = relative(ROOT, full);
    if (ext === ".go") {
      const lines = countLines(full);
      if (isTestFile(relPath, ext)) stats.tests += lines;
      else stats.goSource += lines;
    }
  });
}

scan("apps/desktop/src", (full, ext) => {
  if (ext !== ".ts" && ext !== ".tsx") return;
  const relPath = relative(ROOT, full);
  const lines = countLines(full);
  if (isTestFile(relPath, ext)) stats.tests += lines;
  else stats.tsSource += lines;
});

for (const rel of ["apps/privacy-worker/src", "apps/classifier-worker/src"]) {
  scan(rel, (full, ext) => {
    if (ext === ".rs") stats.rustWorkers += countLines(full);
  });
}

walk(ROOT, (full) => {
  if (extname(full).toLowerCase() === ".md") stats.markdownDocs += 1;
});

const internalDir = join(ROOT, "core/internal");
if (existsSync(internalDir)) {
  stats.goInternalPackages = readdirSync(internalDir, { withFileTypes: true }).filter((d) => d.isDirectory()).length;
}

const nf = new Intl.NumberFormat("en-US");
const fmt = (n) => nf.format(n);

// ---------------------------------------------------------------------------
// AUTO blocks
// ---------------------------------------------------------------------------

function overviewBlock(lang) {
  if (lang === "en") {
    return [
      `**Current version: v${version}** · Kernel: ${KERNEL.name} ${KERNEL.version} (${KERNEL.commit}) · Latest release: ${latest.date} · Official platform: Windows 10/11 x64`,
      "",
      `[![Version](https://img.shields.io/badge/version-v${version}-2F6BFF.svg)](docs/CHANGELOG.md) [![License](https://img.shields.io/badge/license-Apache--2.0%20%7C%20AGPL--3.0-F08C00.svg)](LICENSING.md) [![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-05080F.svg)](#quick-start-official-windows-build)`,
    ].join("\n");
  }
  return [
    `**当前版本：v${version}** · 内核：${KERNEL.name} ${KERNEL.version}（${KERNEL.commit}） · 最新发布：${latest.date} · 官方平台：Windows 10/11 x64`,
    "",
    `[![Version](https://img.shields.io/badge/version-v${version}-2F6BFF.svg)](docs/CHANGELOG.md) [![License](https://img.shields.io/badge/license-Apache--2.0%20%7C%20AGPL--3.0-F08C00.svg)](LICENSING.md) [![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-05080F.svg)](#快速开始)`,
  ].join("\n");
}

function statsBlock(lang) {
  if (lang === "en") {
    return [
      "| Metric | Value |",
      "| --- | ---: |",
      `| Go source (non-test) | ${fmt(stats.goSource)} lines |`,
      `| TypeScript / TSX source (non-test) | ${fmt(stats.tsSource)} lines |`,
      `| Rust model workers | ${fmt(stats.rustWorkers)} lines |`,
      `| Go internal packages (\`core/internal\`) | ${stats.goInternalPackages} |`,
      `| Automated test code (Go / TS / TSX) | ${fmt(stats.tests)} lines |`,
      `| Markdown documents | ${stats.markdownDocs} |`,
      "",
      "_Statistics are computed from the current source tree by `scripts/sync-docs.mjs` on every release._",
    ].join("\n");
  }
  return [
    "| 指标 | 数值 |",
    "| --- | ---: |",
    `| Go 源码（非测试） | ${fmt(stats.goSource)} 行 |`,
    `| TypeScript / TSX 源码（非测试） | ${fmt(stats.tsSource)} 行 |`,
    `| Rust 模型 Worker | ${fmt(stats.rustWorkers)} 行 |`,
    `| Go 内部包（\`core/internal\`） | ${stats.goInternalPackages} 个 |`,
    `| 自动化测试代码（Go / TS / TSX） | ${fmt(stats.tests)} 行 |`,
    `| Markdown 文档 | ${stats.markdownDocs} 个 |`,
    "",
    "_统计数据由 `scripts/sync-docs.mjs` 在每次发布时从当前源码树自动计算。_",
  ].join("\n");
}

function releaseBlock(lang) {
  if (lang === "en") {
    return [
      `**Current release: v${version} (${latest.date})**`,
      "",
      "- Version source of truth: `apps/desktop/package.json`",
      "- Release history: [docs/CHANGELOG.md](docs/CHANGELOG.md)",
      `- Source tag: \`v${version}\``,
      "- Release automation: [scripts/publish-github.ps1](scripts/publish-github.ps1) · [scripts/sync-docs.mjs](scripts/sync-docs.mjs) · [docs/RELEASE.md](docs/RELEASE.md)",
      "- Official downloads: <https://v1.pc.madigi.com/MRA/>",
    ].join("\n");
  }
  return [
    `**当前发布：v${version}（${latest.date}）**`,
    "",
    "- 版本号唯一来源：`apps/desktop/package.json`",
    "- 更新日志：[docs/CHANGELOG.md](docs/CHANGELOG.md)",
    `- 源码标签：\`v${version}\``,
    "- 发布自动化：[scripts/publish-github.ps1](scripts/publish-github.ps1) · [scripts/sync-docs.mjs](scripts/sync-docs.mjs) · [发布流程](docs/RELEASE.md)",
    "- 官方下载：<https://v1.pc.madigi.com/MRA/>",
  ].join("\n");
}

const TARGETS = [
  { file: "README.md", lang: "zh", blocks: ["OVERVIEW", "STATS", "RELEASE"] },
  { file: "README.en.md", lang: "en", blocks: ["OVERVIEW", "STATS", "RELEASE"] },
  { file: "docs/PRODUCT_SPEC.md", lang: "zh", blocks: ["OVERVIEW", "STATS"] },
];

const GENERATORS = { OVERVIEW: overviewBlock, STATS: statsBlock, RELEASE: releaseBlock };

function replaceBlock(text, name, content, file) {
  const re = new RegExp(`<!-- AUTO:${name}:START -->[\\s\\S]*?<!-- AUTO:${name}:END -->`);
  if (!re.test(text)) fail(`missing AUTO:${name} markers in ${file}`);
  return text.replace(re, `<!-- AUTO:${name}:START -->\n${content}\n<!-- AUTO:${name}:END -->`);
}

let stale = [];
for (const target of TARGETS) {
  const sourcePath = join(ROOT, target.file);
  if (!existsSync(sourcePath)) fail(`${target.file} not found`);
  const before = readFileSync(sourcePath, "utf8").replace(/\r\n/g, "\n");
  let after = before;
  for (const block of target.blocks) {
    after = replaceBlock(after, block, GENERATORS[block](target.lang), target.file);
  }
  if (after !== before) {
    if (CHECK) {
      stale.push(target.file);
    } else {
      writeFileSync(sourcePath, after, "utf8");
      console.log(`sync-docs: updated ${target.file}`);
    }
  }
}

if (CHECK) {
  if (stale.length > 0) {
    fail(
      "documentation is out of date in " +
        stale.join(", ") +
        ". Run `node scripts/sync-docs.mjs` to regenerate, then review and commit.",
    );
  }
  console.log(
    `sync-docs: OK (v${version}, ${latest.date}) - README.md, README.en.md, docs/PRODUCT_SPEC.md are up to date`,
  );
} else {
  console.log(
    `sync-docs: v${version} (${latest.date}) | Go ${fmt(stats.goSource)} | TS/TSX ${fmt(stats.tsSource)} | Rust ${fmt(stats.rustWorkers)} | tests ${fmt(stats.tests)} | packages ${stats.goInternalPackages}`,
  );
}
