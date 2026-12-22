import {
  DEFAULT_ROUTE,
  getWorldFilters,
  isWorldRoute
} from "../state.js";
import {
  getCurrentRoute,
  routeLinkAttributes
} from "../navigation.js";

import { el } from "./dom.js";

const SECTIONS = [
  { route: DEFAULT_ROUTE, label: "World" },
  { route: "general", label: "Forums" }
];

function activeRoute() {
  return getCurrentRoute();
}

function ensureVisible(nav, link) {
  const navRect = nav.getBoundingClientRect();
  const linkRect = link.getBoundingClientRect();

  if (linkRect.left < navRect.left) {
    nav.scrollLeft += linkRect.left - navRect.left - 12;
  } else if (linkRect.right > navRect.right) {
    nav.scrollLeft += linkRect.right - navRect.right + 12;
  }
}

function syncNavigation() {
  const route = activeRoute();
  const isWorld = isWorldRoute(route);

  const section = isWorld
    ? DEFAULT_ROUTE
    : "general";

  const nav = document.querySelector(".sidebar-nav");
  const filters = document.getElementById("world-navigation");

  if (!nav || !filters) return;

  for (const link of nav.querySelectorAll(".sidebar-item")) {
    if (link.dataset.route === section) {

      link.setAttribute(
        "aria-current",
        route === section ? "page" : "true"
      );

      ensureVisible(nav, link);

    } else {
      link.removeAttribute("aria-current");
    }
  }

  filters.hidden = !isWorld;

  for (const link of filters.querySelectorAll(".world-filter")) {
    if (link.dataset.route === route) {
      link.setAttribute("aria-current", "page");

      ensureVisible(filters, link);

    } else {
      link.removeAttribute("aria-current");
    }
  }
}

function createWorldFilters() {
  const nav = el("nav", {
    id: "world-navigation",
    class: "world-filters",
    "aria-label": "World news categories"
  });

  for (const filter of getWorldFilters()) {
    nav.appendChild(
      el("a", {
        class: "world-filter",

        ...routeLinkAttributes(filter.route),
        "data-route": filter.route,

        text: filter.label
      })
    );
  }

  nav.hidden = true;

  return nav;
}

export function renderSidebar() {
  const sidebar = document.getElementById("sidebar");

  if (!sidebar) return;

  sidebar.replaceChildren();

  const brand = el(
    "a",
    {
      class: "sidebar-title",
      ...routeLinkAttributes(DEFAULT_ROUTE),
      "aria-label": "SeeAll home"
    },
    el("img", {
      class: "brand-wordmark",
      src: "./icons/wordmark-v2.png",
      alt: "SeeAll.",
      width: "730",
      height: "191"
    })
  );

  const nav = el("nav", {
    class: "sidebar-nav",
    "aria-label": "Main navigation"
  });

  for (const section of SECTIONS) {
    nav.appendChild(
      el("a", {
        class: "sidebar-item",

        ...routeLinkAttributes(section.route),
        "data-route": section.route,

        text: section.label
      })
    );
  }

  const settingsSlot = el("div", {
    id: "masthead-settings",
    class: "masthead-settings"
  });

  const masthead = el(
    "div",
    { class: "masthead-inner" },
    [
      brand,
      nav,
      settingsSlot
    ]
  );

  sidebar.append(
    masthead,
    createWorldFilters()
  );

  window.removeEventListener(
    "hashchange",
    syncNavigation
  );

  window.addEventListener(
    "hashchange",
    syncNavigation
  );

  syncNavigation();
}