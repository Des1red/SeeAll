let CONFIG = null;

const IS_DEV = [
  "localhost",
  "127.0.0.1",
  "[::1]"
].includes(window.location.hostname);

const CONFIG_URL = IS_DEV
  ? "http://localhost:8081/config"
  : "https://seeall.onrender.com/config";

export async function loadConfig() {
  const resp = await fetch(CONFIG_URL, {
    cache: "no-store"
  });

  if (!resp.ok) {
    throw new Error(
      `Configuration request failed: ${resp.status}`
    );
  }

  CONFIG = await resp.json();
}

export function getAPI() {
  return CONFIG.api;
}

export function getAnalyticsURL() {
  return CONFIG?.analytics ?? null;
}