import {
  DEFAULT_ROUTE,
  getRoutes
} from "./state.js";

export const ROUTE_SELECTED_EVENT =
  "seeall:route-selected";

function notifyRouteSelected(
  route,
  browserWindow
) {
  if (
    typeof browserWindow.dispatchEvent !==
      "function" ||
    typeof browserWindow.CustomEvent !==
      "function"
  ) {
    return;
  }

  browserWindow.dispatchEvent(
    new browserWindow.CustomEvent(
      ROUTE_SELECTED_EVENT,
      {
        detail: { route }
      }
    )
  );
}

export function getCurrentRoute(
  location = window.location
) {
  const route = location.hash.startsWith("#")
    ? location.hash.slice(1)
    : location.hash;

  return getRoutes().includes(route)
    ? route
    : DEFAULT_ROUTE;
}

function prefersReducedMotion(browserWindow) {
  if (typeof browserWindow.matchMedia !== "function") {
    return false;
  }

  return browserWindow
    .matchMedia("(prefers-reduced-motion: reduce)")
    .matches;
}

export function scrollToTop(browserWindow = window) {
  browserWindow.scrollTo({
    top: 0,
    left: 0,
    behavior: prefersReducedMotion(browserWindow)
      ? "auto"
      : "smooth"
  });
}

export function navigateTo(
  route,
  browserWindow = window
) {
  if (!getRoutes().includes(route)) {
    return false;
  }

  notifyRouteSelected(
    route,
    browserWindow
  );

  const targetHash = `#${route}`;

  if (browserWindow.location.hash === targetHash) {
    scrollToTop(browserWindow);
    return false;
  }

  browserWindow.location.hash = targetHash;

  return true;
}

export function handleRouteClick(
  event,
  route,
  browserWindow = window
) {
  if (
    event.defaultPrevented ||
    event.button !== 0 ||
    event.ctrlKey ||
    event.metaKey ||
    event.shiftKey ||
    event.altKey
  ) {
    return false;
  }

  event.preventDefault();

  navigateTo(route, browserWindow);

  return true;
}

export function routeLinkAttributes(route) {
  return {
    href: `#${route}`,

    onclick: event => {
      handleRouteClick(event, route);
    }
  };
}