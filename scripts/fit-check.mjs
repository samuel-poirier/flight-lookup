#!/usr/bin/env node
// Render mocked frontend screens at 1024x600 and fail if anything overflows
// or a touch target is smaller than 64x64.

import { createServer } from "node:http";
import { readFileSync, mkdirSync, existsSync, statSync } from "node:fs";
import { extname, join, normalize } from "node:path";
import { spawn } from "node:child_process";
import { fileURLToPath } from "node:url";

const root = join(fileURLToPath(new URL(".", import.meta.url)), "..", "frontend");
const outDir = process.env.SCREENSHOT_DIR || join(fileURLToPath(new URL(".", import.meta.url)), "..", "docs", "screenshots");
mkdirSync(outDir, { recursive: true });

const mime = {
  ".html": "text/html; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".ttf": "font/ttf",
  ".txt": "text/plain; charset=utf-8",
};

const screens = [
  { name: "board", mock: "board" },
  { name: "board-scroll", mock: "scroll" },
  { name: "board-empty", mock: "empty" },
  { name: "board-error", mock: "error" },
  { name: "board-auth", mock: "auth" },
  { name: "settings-source", mock: "settings" },
  { name: "startup", mock: "startup" },
  { name: "settings", mock: "settings" },
  { name: "settings-warning", mock: "settings-warn" },
  { name: "settings-presets", mock: "settings-presets" },
];

function serve() {
  return new Promise((resolve) => {
    const server = createServer((req, res) => {
      const url = new URL(req.url, "http://127.0.0.1");
      let rel = decodeURIComponent(url.pathname);
      if (rel === "/") rel = "/index.html";
      const path = normalize(join(root, rel));
      if (!path.startsWith(root) || !existsSync(path) || !statSync(path).isFile()) {
        res.writeHead(404);
        res.end("not found");
        return;
      }
      res.writeHead(200, { "content-type": mime[extname(path)] || "application/octet-stream" });
      res.end(readFileSync(path));
    });
    server.listen(0, "127.0.0.1", () => resolve(server));
  });
}

async function loadPuppeteer() {
  const prefix = process.env.PUPPETEER_PREFIX || "/tmp/flight-lookup-fit";
  const mod = join(prefix, "node_modules", "puppeteer-core", "lib", "esm", "puppeteer", "puppeteer-core.js");
  if (!existsSync(mod)) {
    mkdirSync(prefix, { recursive: true });
    await new Promise((resolve, reject) => {
      const child = spawn("npm", ["install", "--prefix", prefix, "--no-fund", "--no-audit", "puppeteer-core@24"], { stdio: "inherit" });
      child.on("exit", (code) => (code === 0 ? resolve() : reject(new Error("npm install puppeteer-core failed"))));
    });
  }
  return import(mod);
}

function chromePath() {
  const candidates = [
    process.env.CHROME_PATH,
    "/usr/bin/google-chrome",
    "/usr/bin/google-chrome-stable",
    "/usr/bin/chromium",
    "/usr/bin/chromium-browser",
  ].filter(Boolean);
  for (const path of candidates) {
    if (existsSync(path)) return path;
  }
  throw new Error("Chrome or Chromium is required for the 1024x600 fit check");
}

const puppeteer = await loadPuppeteer();
const server = await serve();
const { port } = server.address();
const browser = await puppeteer.launch({
  executablePath: chromePath(),
  headless: "new",
  args: ["--no-sandbox", "--disable-gpu", "--window-size=1024,600"],
  defaultViewport: { width: 1024, height: 600, deviceScaleFactor: 1 },
});

let failed = false;
try {
  for (const screen of screens) {
    const page = await browser.newPage();
    await page.setViewport({ width: 1024, height: 600, deviceScaleFactor: 1 });
    await page.goto(`http://127.0.0.1:${port}/?mock=${screen.mock}`, { waitUntil: "networkidle0" });
    await page.waitForSelector("#app[data-screen]");
    await new Promise((r) => setTimeout(r, 250));
    if (screen.name === "board-scroll") {
      await page.click('[data-act="down"]');
      await new Promise((r) => setTimeout(r, 100));
    }
    const report = await page.evaluate(() => {
      const problems = [];
      const doc = document.documentElement;
      if (doc.scrollWidth > 1024 || doc.scrollHeight > 600) {
        problems.push(`document overflow ${doc.scrollWidth}x${doc.scrollHeight}`);
      }
      if (document.body.scrollWidth > 1024 || document.body.scrollHeight > 600) {
        problems.push(`body overflow ${document.body.scrollWidth}x${document.body.scrollHeight}`);
      }
      const nodes = [...document.querySelectorAll("button, input, .btn, .primary, .exit, .change, .refresh, .icon-btn")];
      for (const el of nodes) {
        const r = el.getBoundingClientRect();
        if (r.width < 1 && r.height < 1) continue;
        if (r.width + 0.5 < 64 || r.height + 0.5 < 64) {
          problems.push(`touch target ${el.tagName}.${el.className} ${Math.round(r.width)}x${Math.round(r.height)}`);
        }
        if (r.right > 1024.5 || r.bottom > 600.5 || r.left < -0.5 || r.top < -0.5) {
          problems.push(`clipped ${el.tagName}.${el.className} at ${Math.round(r.left)},${Math.round(r.top)} ${Math.round(r.width)}x${Math.round(r.height)}`);
        }
      }
      const screenEl = document.getElementById("app");
      if (screenEl.scrollWidth > 1024 || screenEl.scrollHeight > 600) {
        problems.push(`screen overflow ${screenEl.scrollWidth}x${screenEl.scrollHeight}`);
      }
      return { problems, screen: screenEl.dataset.screen };
    });
    const shot = join(outDir, `${screen.name}-1024x600.png`);
    await page.screenshot({ path: shot });
    console.log(`${screen.name}: ${shot} screen=${report.screen}`);
    if (report.problems.length) {
      failed = true;
      for (const problem of report.problems) console.error(`  ${problem}`);
    }
    await page.close();
  }
} finally {
  await browser.close();
  server.close();
}

if (failed) {
  console.error("1024x600 fit check failed");
  process.exit(1);
}
console.log("1024x600 fit check passed");
