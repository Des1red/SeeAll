import test from "node:test";
import assert from "node:assert/strict";

import {
  createAnalytics,
  STORAGE_KEYS,
  SESSION_TIMEOUT,
  sanitizeArticleURL
} from "../js/analytics/analytics.js";

function memoryStorage() {

  const values = new Map();

  return {
    getItem(key) {
      return values.get(key) ?? null;
    },

    setItem(key, value) {
      values.set(key, String(value));
    },

    removeItem(key) {
      values.delete(key);
    },

    clear() {
      values.clear();
    }
  };
}

function response(status, data = {}) {
  return {
    status,

    async json() {
      return data;
    }
  };
}

function setup() {

  const local = memoryStorage();
  const session = memoryStorage();

  const requests = [];

  let clock = 1700000000000;
  let counter = 0;

  let handler = async () => response(204);

  const dependencies = {
    local,
    session,

    endpoint: () =>
      "https://example.com/analytics/event",

    uuid: () => {
      counter++;

      const suffix = counter
        .toString(16)
        .padStart(12, "0");

      return `00000000-0000-4000-8000-${suffix}`;
    },

    now: () => clock,

    fetcher: async (url, options) => {

      const event = JSON.parse(options.body);

      requests.push(event);

      return handler(event, options);
    }
  };

  return {
    analytics: createAnalytics(dependencies),

    dependencies,
    local,
    session,
    requests,

    advance(ms) {
      clock += ms;
    },

    setHandler(fn) {
      handler = fn;
    }
  };
}

test("no analytics before consent", async () => {

  const s = setup();

  const result = await s.analytics.track(
    "page_view",
    { category: "daily" }
  );

  assert.equal(result, false);
  assert.equal(s.requests.length, 0);

  assert.equal(
    s.local.getItem(STORAGE_KEYS.visitor),
    null
  );

  assert.equal(
    s.session.getItem(STORAGE_KEYS.session),
    null
  );
});

test("declining consent prevents analytics", async () => {

  const s = setup();

  s.analytics.setConsent(false);

  await s.analytics.track(
    "page_view",
    { category: "tech" }
  );

  assert.equal(s.analytics.consent(), "denied");
  assert.equal(s.requests.length, 0);
});

test("first page view creates visitor and session", async () => {

  const s = setup();

  assert.equal(
    s.analytics.setConsent(true),
    true
  );

  const result = await s.analytics.track(
    "page_view",
    { category: "daily" }
  );

  assert.equal(result, true);
  assert.equal(s.requests.length, 2);

  const [start, view] = s.requests;

  assert.equal(start.event_type, "session_start");
  assert.equal(view.event_type, "page_view");

  assert.equal(view.category, "daily");

  assert.equal(start.visitor_id, view.visitor_id);
  assert.equal(start.session_id, view.session_id);

  assert.notEqual(start.id, view.id);

  assert.equal(
    s.local.getItem(STORAGE_KEYS.visitor),
    view.visitor_id
  );
});

test("multiple page views share the same session", async () => {

  const s = setup();

  s.analytics.setConsent(true);

  await Promise.all([
    s.analytics.track(
      "page_view",
      { category: "daily" }
    ),

    s.analytics.track(
      "page_view",
      { category: "tech" }
    ),

    s.analytics.track(
      "page_view",
      { category: "finance" }
    )
  ]);

  assert.equal(s.requests.length, 4);

  assert.deepEqual(
    s.requests.map(e => e.event_type),
    [
      "session_start",
      "page_view",
      "page_view",
      "page_view"
    ]
  );

  const sessions = new Set(
    s.requests.map(e => e.session_id)
  );

  assert.equal(sessions.size, 1);

  const eventIDs = new Set(
    s.requests.map(e => e.id)
  );

  assert.equal(eventIDs.size, 4);
});

test("link clicks preserve article data", async () => {

  const s = setup();

  s.analytics.setConsent(true);

  await s.analytics.track("link_click", {
    category: "tech",
    article_id: "123",
    article_title: "Example article",
    article_url: "https://example.com/article",
    source: "Example News"
  });

  const event = s.requests.at(-1);

  assert.equal(event.event_type, "link_click");
  assert.equal(event.category, "tech");
  assert.equal(event.article_id, "123");
  assert.equal(event.article_title, "Example article");

  assert.equal(
    event.article_url,
    "https://example.com/article"
  );

  assert.equal(event.source, "Example News");
});

test("heartbeat does not generate a page view", async () => {

  const s = setup();

  s.analytics.setConsent(true);

  await s.analytics.track(
    "page_view",
    { category: "daily" }
  );

  s.advance(60000);

  await s.analytics.track("heartbeat");

  assert.deepEqual(
    s.requests.map(e => e.event_type),
    [
      "session_start",
      "page_view",
      "heartbeat"
    ]
  );

  const heartbeat = s.requests.at(-1);

  assert.equal(heartbeat.category, undefined);
  assert.equal(heartbeat.article_id, undefined);
});

test("session is preserved across page reload", async () => {

  const s = setup();

  s.analytics.setConsent(true);

  await s.analytics.track(
    "page_view",
    { category: "daily" }
  );

  const previous = s.requests.at(-1);

  // Simulate reloading the application.
  const reloaded = createAnalytics(s.dependencies);

  await reloaded.track(
    "page_view",
    { category: "tech" }
  );

  const current = s.requests.at(-1);

  assert.equal(s.requests.length, 3);

  assert.equal(
    previous.visitor_id,
    current.visitor_id
  );

  assert.equal(
    previous.session_id,
    current.session_id
  );
});

test("expired local session creates a new session", async () => {

  const s = setup();

  s.analytics.setConsent(true);

  await s.analytics.track(
    "page_view",
    { category: "daily" }
  );

  const first = s.requests.at(-1);

  s.advance(SESSION_TIMEOUT);

  await s.analytics.track(
    "page_view",
    { category: "tech" }
  );

  const second = s.requests.at(-1);

  assert.equal(first.visitor_id, second.visitor_id);

  assert.notEqual(
    first.session_id,
    second.session_id
  );

  assert.equal(s.requests.length, 4);
});

test("backend session expiration triggers recovery", async () => {

  const s = setup();

  s.analytics.setConsent(true);

  await s.analytics.track(
    "page_view",
    { category: "daily" }
  );

  let rejected = false;

  s.setHandler(async event => {

    if (
      event.event_type === "page_view" &&
      !rejected
    ) {
      rejected = true;

      return response(409, {
        error: "session_expired"
      });
    }

    return response(204);
  });

  const result = await s.analytics.track(
    "page_view",
    { category: "sports" }
  );

  assert.equal(result, true);

  const [original, start, retry] =
    s.requests.slice(-3);

  assert.equal(start.event_type, "session_start");

  assert.equal(original.id, retry.id);

  assert.equal(
    original.visitor_id,
    retry.visitor_id
  );

  assert.notEqual(
    original.session_id,
    retry.session_id
  );

  assert.equal(retry.category, "sports");
});

test("failed session start reuses its original event ID", async () => {

  const s = setup();

  s.analytics.setConsent(true);

  s.setHandler(async () => {
    throw new Error("Network unavailable");
  });

  const failed = await s.analytics.track(
    "page_view",
    { category: "daily" }
  );

  assert.equal(failed, false);
  assert.equal(s.requests.length, 1);

  const original = s.requests[0];

  s.setHandler(async () => response(204));

  const recovered = await s.analytics.track(
    "page_view",
    { category: "tech" }
  );

  assert.equal(recovered, true);

  const retry = s.requests[1];

  assert.equal(original.id, retry.id);

  assert.equal(
    original.session_id,
    retry.session_id
  );
});

test("network failure does not block future events", async () => {

  const s = setup();

  s.analytics.setConsent(true);

  s.setHandler(async () => {
    throw new Error("Network unavailable");
  });

  assert.equal(
    await s.analytics.track(
      "page_view",
      { category: "daily" }
    ),
    false
  );

  s.setHandler(async () => response(204));

  assert.equal(
    await s.analytics.track(
      "page_view",
      { category: "tech" }
    ),
    true
  );
});

test("withdrawal removes tracking identifiers", async () => {

  const s = setup();

  s.analytics.setConsent(true);

  await s.analytics.track(
    "page_view",
    { category: "daily" }
  );

  const count = s.requests.length;

  s.analytics.setConsent(false);

  assert.equal(s.analytics.isEnabled(), false);

  assert.equal(
    s.local.getItem(STORAGE_KEYS.visitor),
    null
  );

  assert.equal(
    s.session.getItem(STORAGE_KEYS.session),
    null
  );

  await s.analytics.track(
    "page_view",
    { category: "finance" }
  );

  assert.equal(s.requests.length, count);
});

test("withdrawal cancels queued events", async () => {

  const s = setup();

  s.analytics.setConsent(true);

  const first = s.analytics.track(
    "page_view",
    { category: "daily" }
  );

  const second = s.analytics.track(
    "page_view",
    { category: "tech" }
  );

  s.analytics.setConsent(false);

  assert.equal(await first, false);
  assert.equal(await second, false);

  assert.equal(s.requests.length, 0);
});

test("withdrawal aborts active HTTP request", async () => {

  const s = setup();

  s.analytics.setConsent(true);

  let requestStarted;

  const started = new Promise(resolve => {
    requestStarted = resolve;
  });

  s.setHandler(async (event, options) => {

    return new Promise((resolve, reject) => {

      options.signal.addEventListener(
        "abort",
        () => reject(new Error("Aborted")),
        { once: true }
      );

      requestStarted();
    });
  });

  const pending = s.analytics.track(
    "page_view",
    { category: "daily" }
  );

  await started;

  s.analytics.setConsent(false);

  assert.equal(await pending, false);
  assert.equal(s.requests.length, 1);

  assert.equal(
    s.session.getItem(STORAGE_KEYS.session),
    null
  );
});

test("withdrawal in another tab stops analytics", async () => {

  const s = setup();

  s.analytics.setConsent(true);

  await s.analytics.track(
    "page_view",
    { category: "daily" }
  );

  const count = s.requests.length;

  s.local.setItem(
    STORAGE_KEYS.consent,
    "denied"
  );

  s.local.removeItem(STORAGE_KEYS.visitor);

  s.analytics.syncConsent();

  await s.analytics.track("heartbeat");

  assert.equal(s.requests.length, count);

  assert.equal(
    s.session.getItem(STORAGE_KEYS.session),
    null
  );
});

test("consent granted again creates a fresh identity", async () => {

  const s = setup();

  s.analytics.setConsent(true);

  await s.analytics.track(
    "page_view",
    { category: "daily" }
  );

  const first = s.requests.at(-1);

  s.analytics.setConsent(false);
  s.analytics.setConsent(true);

  await s.analytics.track(
    "page_view",
    { category: "tech" }
  );

  const second = s.requests.at(-1);

  assert.notEqual(
    first.visitor_id,
    second.visitor_id
  );

  assert.notEqual(
    first.session_id,
    second.session_id
  );
});

test("missing analytics endpoint disables collection", async () => {

  const s = setup();

  const analytics = createAnalytics({
    ...s.dependencies,

    endpoint: () => null
  });

  analytics.setConsent(true);

  const result = await analytics.track(
    "page_view",
    { category: "daily" }
  );

  assert.equal(result, false);
  assert.equal(s.requests.length, 0);
});

test("unavailable browser storage fails safely", async () => {

  const s = setup();

  const brokenStorage = {
    getItem() {
      throw new Error("Storage blocked");
    },

    setItem() {
      throw new Error("Storage blocked");
    },

    removeItem() {
      throw new Error("Storage blocked");
    }
  };

  const analytics = createAnalytics({
    ...s.dependencies,

    local: brokenStorage
  });

  assert.equal(
    analytics.setConsent(true),
    false
  );

  assert.equal(
    await analytics.track(
      "page_view",
      { category: "daily" }
    ),
    false
  );

  assert.equal(s.requests.length, 0);
});

test("article URLs are sanitized before transmission", () => {

  assert.equal(
    sanitizeArticleURL(
      "https://example.com/article?token=123&utm_source=x#section"
    ),
    "https://example.com/article"
  );

  assert.equal(
    sanitizeArticleURL(
      "https://news.ycombinator.com/item?id=123&utm_source=x"
    ),
    "https://news.ycombinator.com/item?id=123"
  );

  assert.equal(
    sanitizeArticleURL("javascript:alert(1)"),
    null
  );

  assert.equal(
    sanitizeArticleURL("https://user:pass@example.com/"),
    null
  );
});