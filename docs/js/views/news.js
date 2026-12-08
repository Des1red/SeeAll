import { fetchByType } from "../data/aggregate.js";
import { page, el } from "../components/dom.js";
import { createFeed } from "../components/feed.js";

function startFeedPolling({ type, feed, body }) {

  let pendingNew = [];
  let newBanner = null;
  let stopped = false;

  const knownIds = new Set(feed.getPosts().map(p => p.id));

  function showNewBanner(count) {
    const label =
      count === 1
        ? "Show 1 new article"
        : `Show ${count} new articles`;
  
    if (newBanner) {
      newBanner.textContent = label;
      return;
    }
  
    newBanner = el("button", {
      class: "new-post-banner",
      type: "button",
      text: label
    });


    body.prepend(newBanner);
}

async function pollUpdates() {

  if (document.hidden) return;

  const latest = await fetchByType(type);
  if (!latest) return;
  latest.sort((a, b) => b.time - a.time);

  const fresh = [];

  for (const p of latest) {

    if (knownIds.has(p.id)) {
      break;
    }
  
    if (!pendingNew.some(x => x.id === p.id)) {
      fresh.push(p);
    }
  }

  if (!fresh.length) return;

  pendingNew = [...fresh, ...pendingNew];

  showNewBanner(pendingNew.length);
}
async function loop() {
    await pollUpdates();  // immediate check
    while (!stopped) {

      await new Promise(r => setTimeout(r, 30000));

      if (stopped) break;

      await pollUpdates();
    }
  }

  loop();

  return () => {
    stopped = true;
  };
}

export async function renderNews(app, { title, type, loading, polling = false }) {

  const { page: layout, body } = page(title, type);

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
  if (!posts) return;
  posts.sort((a, b) => b.time - a.time);

  feed.setPosts(posts);

  let stopPolling = null;

  if (polling) {
    stopPolling = startFeedPolling({ type, feed, body });
  }

  return () => {
    if (stopPolling) stopPolling();
    feed.cleanup();
  };
}