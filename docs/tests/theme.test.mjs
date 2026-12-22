import test from "node:test";
import assert from "node:assert/strict";

import {
  readFileSync,
  existsSync
} from "node:fs";

import {
  THEME_COLORS
} from "../js/theme.js";

const root = new URL("../", import.meta.url);

function read(path) {
  return readFileSync(
    new URL(path, root),
    "utf8"
  );
}

const indexCSS = read("css/index.css");
const theme = read("css/theme.css");

const html = read("index.html");
const worker = read("service-worker.js");

const manifest = JSON.parse(
  read("manifest.json")
);

function themeColor(name, source = theme) {
  const expression = new RegExp(
    `--${name}:\\s*(#[0-9a-f]{6})\\s*;`,
    "i"
  );

  const match = source.match(expression);

  assert.ok(
    match,
    `Missing theme colour: ${name}`
  );

  return match[1].toLowerCase();
}

function lightThemeBlock() {
  const match = theme.match(
    /html\[data-theme="light"\]\s*\{([\s\S]*?)\}/
  );

  assert.ok(
    match,
    "Missing light theme declaration"
  );

  return match[1];
}

test("light theme has sufficient contrast", () => {

  const light = lightThemeBlock();
  const background = themeColor("bg", light);

  assert.ok(
    contrast(
      themeColor("text", light),
      background
    ) >= 4.5
  );

  assert.ok(
    contrast(
      themeColor("text-muted", light),
      background
    ) >= 4.5
  );

  assert.ok(
    contrast(
      themeColor("accent-text", light),
      background
    ) >= 4.5
  );

  assert.ok(
    contrast(
      themeColor("accent-contrast", light),
      themeColor("accent", light)
    ) >= 4.5
  );
});

test("runtime theme colours match CSS", () => {

  assert.equal(
    themeColor("bg"),
    THEME_COLORS.dark
  );

  assert.equal(
    themeColor(
      "bg",
      lightThemeBlock()
    ),
    THEME_COLORS.light
  );
});

function luminance(hex) {
  const values = hex
    .slice(1)
    .match(/.{2}/g)
    .map(value => parseInt(value, 16) / 255)
    .map(value =>
      value <= 0.04045
        ? value / 12.92
        : ((value + 0.055) / 1.055) ** 2.4
    );

  return (
    values[0] * 0.2126 +
    values[1] * 0.7152 +
    values[2] * 0.0722
  );
}

function contrast(first, second) {
  const a = luminance(first);
  const b = luminance(second);

  return (
    (Math.max(a, b) + 0.05) /
    (Math.min(a, b) + 0.05)
  );
}

const imports = [
  ...indexCSS.matchAll(
    /@import\s+["']([^"']+)["'];/g
  )
].map(match => match[1]);

test("all modular stylesheets exist", () => {
  assert.equal(imports.length, 13);

  const indexURL = new URL(
    "css/index.css",
    root
  );

  for (const path of imports) {
    assert.ok(
      existsSync(new URL(path, indexURL)),
      `Missing stylesheet: ${path}`
    );
  }
});

test("both locally hosted fonts exist", () => {
  for (const path of [
    "fonts/Inter.ttf",
    "fonts/SourceSerif4.ttf",
    "fonts/Inter-OFL.txt",
    "fonts/SourceSerif4-OFL.txt"
  ]) {
    assert.ok(
      existsSync(new URL(path, root)),
      `Missing font asset: ${path}`
    );
  }
});

test("HTML loads the new stylesheet entry", () => {
  assert.ok(
    html.includes('href="./css/index.css"')
  );

  assert.ok(
    !html.includes("./css/style.css")
  );
});

test("old sidebar overlay has been removed", () => {
  assert.ok(
    !html.includes('id="sidebar-overlay"')
  );
});

test("primary text has sufficient contrast", () => {
  assert.ok(
    contrast(
      themeColor("text"),
      themeColor("bg")
    ) >= 4.5
  );
});

test("secondary text has sufficient contrast", () => {
  assert.ok(
    contrast(
      themeColor("text-muted"),
      themeColor("bg")
    ) >= 4.5
  );
});

test("accent text has sufficient contrast", () => {
  assert.ok(
    contrast(
      themeColor("accent-text"),
      themeColor("bg")
    ) >= 4.5
  );
});

test("bronze buttons have sufficient contrast", () => {
  assert.ok(
    contrast(
      themeColor("accent-contrast"),
      themeColor("accent")
    ) >= 4.5
  );
});

test("PWA theme matches CSS background", () => {
  const background = themeColor("bg");

  assert.equal(
    manifest.theme_color.toLowerCase(),
    background
  );

  assert.equal(
    manifest.background_color.toLowerCase(),
    background
  );

  const meta = html.match(
    /name="theme-color"\s+content="([^"]+)"/
  );

  assert.ok(meta);

  assert.equal(
    meta[1].toLowerCase(),
    background
  );
});

test("service worker includes all stylesheets", () => {
  for (const path of imports) {
    const asset = `./css/${path.slice(2)}`;

    assert.ok(
      worker.includes(`"${asset}"`),
      `Missing cached stylesheet: ${asset}`
    );
  }

  assert.ok(
    worker.includes('"./css/index.css"')
  );

  assert.ok(
    !worker.includes("./css/style.css")
  );
});

test("all precached files exist", () => {
  const core = worker.match(
    /const CORE_ASSETS\s*=\s*\[([\s\S]*?)\];/
  );

  assert.ok(core);

  const assets = [
    ...core[1].matchAll(/"([^"]+)"/g)
  ].map(match => match[1]);

  assert.ok(assets.length > 0);

  for (const asset of assets) {
    assert.ok(
      existsSync(new URL(asset, root)),
      `Missing precache asset: ${asset}`
    );
  }
});