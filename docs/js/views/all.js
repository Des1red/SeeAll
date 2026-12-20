import { renderNews } from "./news.js";

export function renderAll(app) {
  return renderNews(app, {
    title: "All News",
    type: "all",
    loading: "Loading latest news...",
    polling: true
  });
}