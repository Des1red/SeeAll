import { getRoutes } from "../state.js";
import { el } from "./dom.js";

const ROUTE_LABELS = {
  daily: "Daily",
  general: "General",
  greece: "Greece",
  tech: "Technology",
  sports: "Sports",
  finance: "Finance"
};

function activeRoute() {
  const hash = window.location.hash.slice(1);

  return getRoutes().includes(hash)
    ? hash
    : "daily";
}

function syncNavigation() {
  const route = activeRoute();

  const nav = document.querySelector(".sidebar-nav");

  if (!nav) return;

  let current = null;

  for (const link of nav.querySelectorAll(".sidebar-item")) {
    if (link.dataset.route === route) {
      link.setAttribute("aria-current", "page");
      current = link;
    } else {
      link.removeAttribute("aria-current");
    }
  }

  if (!current) return;

  const navRect = nav.getBoundingClientRect();
  const linkRect = current.getBoundingClientRect();

  if (linkRect.left < navRect.left) {
    nav.scrollLeft += linkRect.left - navRect.left - 16;
  } else if (linkRect.right > navRect.right) {
    nav.scrollLeft += linkRect.right - navRect.right + 16;
  }
}

export function renderSidebar() {
  const sidebar = document.getElementById("sidebar");

  if (!sidebar) return;

  sidebar.replaceChildren();

  const brand = el(
    "a",
    {
      class: "sidebar-title",
      href: "#daily",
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
    "aria-label": "News categories"
  });

  for (const route of getRoutes()) {
    nav.appendChild(
      el("a", {
        class: "sidebar-item",

        href: `#${route}`,
        "data-route": route,

        text: ROUTE_LABELS[route] ?? route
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

  sidebar.appendChild(masthead);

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