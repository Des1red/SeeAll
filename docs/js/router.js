import { render } from "./render.js";
import { emitError } from "./errors/errors.js";

import {
  DEFAULT_ROUTE,
  setView,
  getView,
  getRoutes
} from "./state.js";

import {
  trackPageView
} from "./analytics/tracker.js";
import {
  navigateTo,
  scrollToTop
} from "./navigation.js";

export function initRouter() {
  window.addEventListener("hashchange", route);
  route();
}

function route() {

  const hash = window.location.hash.replace("#", "");
  const routes = getRoutes();

  if (!hash) {
    navigateTo(DEFAULT_ROUTE);
    return;
  }

  if (!routes.includes(hash)) {
    emitError("router", `Unknown route "${hash}"`);

    navigateTo(DEFAULT_ROUTE);

    return;
  }

  scrollToTop();
  
  if (hash !== getView()) {
    setView(hash);
  }

  void trackPageView(hash);

  render(hash);
}