import { views } from "./views/index.js";
import { DEFAULT_ROUTE } from "./state.js";
import { navigateTo } from "./navigation.js";

const app = document.getElementById("app");

let cleanup = null;
let generation = 0;

export async function render(view) {

  const current = ++generation;

  cleanup?.();
  cleanup = null;

  app.replaceChildren();

  const renderer = views[view];

  if (!renderer) {
    navigateTo(DEFAULT_ROUTE);
    return;
  }

  const nextCleanup = await renderer(app);

  if (current !== generation) {
    nextCleanup?.();
    return;
  }

  cleanup = nextCleanup ?? null;
}