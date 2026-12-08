export const STORAGE_KEYS = Object.freeze({
  consent: "seeall.analytics.consent",
  visitor: "seeall.analytics.visitor",
  session: "seeall.analytics.session"
});

export const SESSION_TIMEOUT = 30 * 60 * 1000;

const MAX_PENDING_EVENTS = 32;

function read(storage, key) {
  try {
    return storage?.getItem(key) ?? null;
  } catch {
    return null;
  }
}

function write(storage, key, value) {
  try {
    if (!storage) return false;

    storage.setItem(key, value);
    return true;
  } catch {
    return false;
  }
}

function remove(storage, key) {
  try {
    storage?.removeItem(key);
  } catch {
    // Storage may be unavailable.
  }
}

export function createAnalytics({
  local,
  session,
  endpoint,
  fetcher,
  uuid,
  now = () => Date.now()
}) {

  let queue = Promise.resolve();
  let pending = 0;

  let generation = 0;
  let controller = null;
  let sessionState = null;
  let blocked = false;

  function consent() {
    if (blocked) return "denied";

    const value = read(local, STORAGE_KEYS.consent);

    if (value === "granted" || value === "denied") {
      return value;
    }

    return null;
  }

  function isEnabled() {
    return consent() === "granted";
  }

  function invalidate() {
    generation++;

    controller?.abort();

    sessionState = null;

    remove(session, STORAGE_KEYS.session);
  }

  function setConsent(granted) {
    if (!granted) {
      blocked = true;

      write(local, STORAGE_KEYS.consent, "denied");

      invalidate();

      remove(local, STORAGE_KEYS.visitor);

      return true;
    }

    if (!write(local, STORAGE_KEYS.consent, "granted")) {
      return false;
    }

    blocked = false;

    return true;
  }

  function syncConsent() {
    blocked = false;

    if (!isEnabled()) {
      invalidate();
    }
  }

  function getVisitor() {
    let visitor = read(local, STORAGE_KEYS.visitor);

    if (!visitor) {
      visitor = uuid();

      if (!write(local, STORAGE_KEYS.visitor, visitor)) {
        return null;
      }

      // Re-read in case another tab initialized it.
      visitor = read(local, STORAGE_KEYS.visitor);
    }

    return visitor;
  }

  function saveSession() {
    if (!sessionState) return;

    write(
      session,
      STORAGE_KEYS.session,
      JSON.stringify(sessionState)
    );
  }

  function createSession(visitorID) {
    sessionState = {
      id: uuid(),
      visitorID,
      startEventID: uuid(),
      started: false,
      lastSeen: now()
    };

    saveSession();

    return sessionState;
  }

  function getSession(visitorID) {
    if (!sessionState) {
      try {
        sessionState = JSON.parse(
          read(session, STORAGE_KEYS.session)
        );
      } catch {
        sessionState = null;
      }
    }

    if (
      !sessionState ||
      sessionState.visitorID !== visitorID ||
      typeof sessionState.id !== "string" ||
      typeof sessionState.startEventID !== "string" ||
      !Number.isFinite(sessionState.lastSeen) ||
      now() - sessionState.lastSeen >= SESSION_TIMEOUT
    ) {
      return createSession(visitorID);
    }

    return sessionState;
  }

  function isCurrent(version, visitorID) {
    return (
      version === generation &&
      isEnabled() &&
      read(local, STORAGE_KEYS.visitor) === visitorID
    );
  }

  async function send(event, version) {
    if (!isCurrent(version, event.visitor_id)) {
      return "failed";
    }

    const url = endpoint();

    if (!url) return "failed";

    const request = new AbortController();
    controller = request;

    const timeout = setTimeout(() => {
      request.abort();
    }, 10000);

    try {
      const response = await fetcher(url, {
        method: "POST",
        headers: {
          "Content-Type": "application/json"
        },
        credentials: "omit",
        cache: "no-store",
        keepalive: true,
        signal: request.signal,
        body: JSON.stringify(event)
      });

      if (!isCurrent(version, event.visitor_id)) {
        return "failed";
      }

      if (response.status === 204) {
        return "ok";
      }

      if (response.status === 409) {
        const data = await response.json();

        if (data.error === "session_expired") {
          return "expired";
        }

        if (data.error === "session_conflict") {
          return "expired";
        }
      }

      return "failed";

    } catch {
      return "failed";

    } finally {
      clearTimeout(timeout);

      if (controller === request) {
        controller = null;
      }
    }
  }

  async function startSession(current, visitorID, version) {
    if (current.started) return "ok";

    const result = await send({
      id: current.startEventID,
      visitor_id: visitorID,
      session_id: current.id,
      event_type: "session_start"
    }, version);

    if (
      result === "ok" &&
      isCurrent(version, visitorID)
    ) {
      current.started = true;
      current.lastSeen = now();

      saveSession();
    }

    return result;
  }

  async function process(eventID, type, data, version) {
    if (version !== generation || !isEnabled()) {
      return false;
    }

    if (!endpoint()) return false;

    const visitorID = getVisitor();

    if (!visitorID) return false;

    let current = getSession(visitorID);

    // One recovery attempt if the server rejects an
    // expired or conflicting session.
    for (let attempt = 0; attempt < 2; attempt++) {

      if (!isCurrent(version, visitorID)) {
        return false;
      }

      const started = await startSession(
        current,
        visitorID,
        version
      );

      if (!isCurrent(version, visitorID)) {
        return false;
      }

      if (started === "expired" && attempt === 0) {
        current = createSession(visitorID);
        continue;
      }

      if (started !== "ok") {
        return false;
      }

      const result = await send({
        ...data,
        id: eventID,
        visitor_id: visitorID,
        session_id: current.id,
        event_type: type
      }, version);

      if (!isCurrent(version, visitorID)) {
        return false;
      }

      if (result === "ok") {
        current.lastSeen = now();

        saveSession();

        return true;
      }

      if (result === "expired" && attempt === 0) {
        current = createSession(visitorID);
        continue;
      }

      return false;
    }

    return false;
  }

  function track(type, data = {}) {
    if (!isEnabled() || pending >= MAX_PENDING_EVENTS) {
      return Promise.resolve(false);
    }

    const version = generation;
    const eventData = { ...data };

    let eventID;

    try {
      eventID = uuid();
    } catch {
      return Promise.resolve(false);
    }

    pending++;

    const task = queue
      .then(() => process(
        eventID,
        type,
        eventData,
        version
      ))
      .catch(() => false)
      .finally(() => {
        pending--;
      });

    queue = task;

    return task;
  }

  return {
    consent,
    setConsent,
    syncConsent,
    isEnabled,
    track
  };
}

export function sanitizeArticleURL(value) {
  try {
    const url = new URL(value);

    if (
      !["http:", "https:"].includes(url.protocol) ||
      url.username ||
      url.password
    ) {
      return null;
    }

    const hackerNewsID =
      url.hostname === "news.ycombinator.com" &&
      url.pathname === "/item"
        ? url.searchParams.get("id")
        : null;

    url.hash = "";
    url.search = "";

    if (
      hackerNewsID &&
      /^\d{1,20}$/.test(hackerNewsID)
    ) {
      url.searchParams.set("id", hackerNewsID);
    }

    return url.href;

  } catch {
    return null;
  }
}