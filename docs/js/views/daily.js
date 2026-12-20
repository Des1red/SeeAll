import { renderNews } from "./news.js";

export function renderDaily(app) {
  return renderNews(app, {
    title: "International",
    type: "daily",
    loading: "Loading international news...",
    polling: true
  });
}