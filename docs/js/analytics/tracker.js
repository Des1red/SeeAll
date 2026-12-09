import { getAnalyticsURL } from "../bootstrap/config.js";
import { getRoutes } from "../state.js";
import {
  createAnalytics,
  sanitizeArticleURL
} from "./analytics.js";

const HEARTBEAT_INTERVAL = 60 * 1000;
const ACTIVE_TIMEOUT = 5 * 60 * 1000;

function getStorage(name) {
  try {
    return window[name];
  } catch {
    return null;
  }
}

const analytics = createAnalytics({
  local: getStorage("localStorage"),
  session: getStorage("sessionStorage"),

  endpoint: getAnalyticsURL,

  fetcher: (...args) => fetch(...args),

  uuid: () => crypto.randomUUID()
});

let initialized = false;
let lastActivity = Date.now();

function markActivity() {
  if (!document.hidden) {
    lastActivity = Date.now();
  }
}

export function initAnalytics() {
  if (initialized) return;

  initialized = true;

  window.addEventListener("pointerdown", markActivity);

  window.addEventListener("keydown", markActivity);

  window.addEventListener("scroll", markActivity, {
    passive: true
  });

  window.addEventListener("focus", markActivity);

  document.addEventListener(
    "visibilitychange",
    markActivity
  );

  window.setInterval(() => {
    if (!analytics.isEnabled()) return;

    if (document.hidden) return;

    if (!document.hasFocus()) return;

    if (Date.now() - lastActivity >= ACTIVE_TIMEOUT) {
      return;
    }

    void analytics.track("heartbeat");

  }, HEARTBEAT_INTERVAL);
}

export function getAnalyticsConsent() {
  return analytics.consent();
}

export function setAnalyticsConsent(granted) {
  const result = analytics.setConsent(granted);

  if (granted && result) {
    markActivity();
  }

  return result;
}

export function syncAnalyticsConsent() {
  analytics.syncConsent();
}

export function trackPageView(category) {
  if (!getRoutes().includes(category)) {
    return Promise.resolve(false);
  }

  markActivity();

  return analytics.track("page_view", {
    category
  });
}

export function trackLinkClick(post, category) {

  if (!post || !getRoutes().includes(category)) {
    return Promise.resolve(false);
  }

  if (
    post.id == null ||
    !post.title ||
    !post.url ||
    !post.source
  ) {
    return Promise.resolve(false);
  }

  const articleURL = sanitizeArticleURL(post.url);

  if (!articleURL) {
    return Promise.resolve(false);
  }

  markActivity();

  return analytics.track("link_click", {
    category,

    article_id: String(post.id),
    article_title: String(post.title),
    article_url: articleURL,

    source: String(post.source)
  });
}