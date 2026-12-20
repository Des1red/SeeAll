import { fetchByType } from "../data/aggregate.js";
import { page, el } from "../components/dom.js";
import { createFeed } from "../components/feed.js";
import {
  getWorldFilters,
} from "../state.js";

const POLL_INTERVAL = 30000;

function postKey(post) {
  return post.url || `${post.source}:${post.id}`;
}

function startFeedPolling({ type, feed, body }) {

  let newBanner = null;
  let stopped = false;
  let polling = false;

  const pendingNew = new Map();

  const knownIds = new Set(
    feed.getPosts().map(postKey)
  );

  /* =====================================
     NEW ARTICLES BANNER
  ===================================== */

  function showNewBanner() {
    const count = pendingNew.size;

    if (!count) return;

    const label = count === 1
      ? "↑ Show 1 new article"
      : `↑ Show ${count} new articles`;

    if (newBanner) {
      newBanner.textContent = label;
      return;
    }

    newBanner = el("button", {
      class: "new-post-banner",
      type: "button",
      text: label
    });

    newBanner.addEventListener("click", () => {
      const posts = [...pendingNew.values()];

      posts.sort((a, b) => b.time - a.time);

      for (const post of posts) {
        knownIds.add(postKey(post));
      }

      pendingNew.clear();

      newBanner.remove();
      newBanner = null;

      feed.appendNew(posts);

      body.scrollIntoView({
        block: "start"
      });
    });

    body.prepend(newBanner);
  }

  /* =====================================
     POLLING
  ===================================== */

  async function pollUpdates() {
    if (
      stopped ||
      polling ||
      document.hidden ||
      !body.isConnected
    ) {
      return;
    }

    polling = true;

    try {
      const latest = await fetchByType(type);

      if (
        stopped ||
        !body.isConnected ||
        !Array.isArray(latest)
      ) {
        return;
      }

      for (const post of latest) {
        const key = postKey(post);

        if (
          knownIds.has(key) ||
          pendingNew.has(key)
        ) {
          continue;
        }

        pendingNew.set(key, post);
      }

      showNewBanner();

    } finally {
      polling = false;
    }
  }

  const timer = window.setInterval(() => {
    void pollUpdates();
  }, POLL_INTERVAL);

  function onVisibilityChange() {
    if (!document.hidden) {
      void pollUpdates();
    }
  }

  document.addEventListener(
    "visibilitychange",
    onVisibilityChange
  );

  /* =====================================
     CLEANUP
  ===================================== */

  return () => {
    stopped = true;

    window.clearInterval(timer);

    document.removeEventListener(
      "visibilitychange",
      onVisibilityChange
    );

    newBanner?.remove();

    pendingNew.clear();
  };
}

function createWorldFilters(category) {
  const nav = el("nav", {
    class: "world-filters",
    "aria-label": "World news categories"
  });

  for (const filter of getWorldFilters()) {

    const link = el("a", {
      class: "world-filter",
      href: `#${filter.route}`,
      text: filter.label
    });

    if (filter.route === category) {
      link.setAttribute("aria-current", "page");
    }

    nav.appendChild(link);
  }

  return nav;
}
/* =====================================
   NEWS VIEW
===================================== */

export async function renderNews(
  app,
  {
    title,
    type,
    loading,
    polling = false
  }
) {

  const { page: layout, body } = page(
    title,
    type
  );

  body.appendChild(
    el("p", {
      class: "feed-loading",
      role: "status",
      text: loading
    })
  );

  app.appendChild(layout);

  const feed = createFeed(body, type);

  const posts = await fetchByType(type);

  if (!layout.isConnected) return;

  if (!Array.isArray(posts)) {
    body.replaceChildren(
      el("p", {
        text: "No articles available."
      })
    );

    return;
  }

  posts.sort((a, b) => b.time - a.time);

  feed.setPosts(posts);

  let stopPolling = null;

  if (polling) {
    stopPolling = startFeedPolling({
      type,
      feed,
      body
    });
  }

  return () => {
    stopPolling?.();
    feed.cleanup();
  };
}