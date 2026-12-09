import { renderNews } from "./news.js";

export function renderDaily(app) {
  return renderNews(app, {
    title: "World News",
    type: "daily",
    loading: "Loading world news...",
    polling: true
  });
}