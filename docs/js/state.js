export const DEFAULT_ROUTE = "all";

const WORLD_FILTERS = [
  { route: "all", label: "All" },
  { route: "daily", label: "International" },
  { route: "greece", label: "Greece" },
  { route: "tech", label: "Technology" },
  { route: "sports", label: "Sports" },
  { route: "finance", label: "Finance" }
];

const ROUTES = [
  ...WORLD_FILTERS.map(filter => filter.route),
  "general"
];

const state = {
  view: DEFAULT_ROUTE
};

export function getWorldFilters() {
  return WORLD_FILTERS;
}

export function isWorldRoute(route) {
  return WORLD_FILTERS.some(
    filter => filter.route === route
  );
}

export function getRoutes() {
  return ROUTES;
}

export function setView(view) {
  state.view = view;
}

export function getView() {
  return state.view;
}