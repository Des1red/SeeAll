import { renderNews } from "./news.js";

export function renderGeneral(app) {
  return renderNews(app, {
    title: "Forums & Discussions",
    type: "general",
    loading: "Loading discussions...",
    polling: true
  });
}