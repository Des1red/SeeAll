export const THEME_STORAGE_KEY =
  "seeall.theme";

export const THEME_COLORS = Object.freeze({
  dark: "#302e2a",
  light: "#f2ede4"
});

const DEFAULT_THEME = "dark";

function normalizeTheme(theme) {
  return theme === "light"
    ? "light"
    : DEFAULT_THEME;
}

export function createThemeController({
  storage,
  root,
  themeColorMeta
}) {
  if (!root?.dataset) {
    throw new Error(
      "Theme controller requires a document root."
    );
  }

  function apply(theme) {
    const next = normalizeTheme(theme);

    root.dataset.theme = next;

    themeColorMeta?.setAttribute(
      "content",
      THEME_COLORS[next]
    );

    return next;
  }

  function readStoredTheme() {
    if (!storage) {
      return DEFAULT_THEME;
    }

    try {
      return normalizeTheme(
        storage.getItem(THEME_STORAGE_KEY)
      );
    } catch {
      return DEFAULT_THEME;
    }
  }

  function current() {
    return normalizeTheme(
      root.dataset.theme
    );
  }

  function init() {
    return apply(readStoredTheme());
  }

  function set(theme) {
    const next = apply(theme);

    if (!storage) {
      return {
        theme: next,
        saved: false
      };
    }

    try {
      storage.setItem(
        THEME_STORAGE_KEY,
        next
      );

      return {
        theme: next,
        saved: true
      };

    } catch {
      return {
        theme: next,
        saved: false
      };
    }
  }

  function toggle() {
    return set(
      current() === "light"
        ? "dark"
        : "light"
    );
  }

  function sync() {
    return apply(readStoredTheme());
  }

  return Object.freeze({
    init,
    set,
    toggle,
    sync,
    current
  });
}

let browserController = null;

function getBrowserController() {
  if (browserController) {
    return browserController;
  }

  let storage = null;

  try {
    storage = window.localStorage;
  } catch {
    // Theme still works for the current page.
  }

  browserController = createThemeController({
    storage,

    root: document.documentElement,

    themeColorMeta: document.querySelector(
      'meta[name="theme-color"]'
    )
  });

  return browserController;
}

export function initTheme() {
  return getBrowserController().init();
}

export function getTheme() {
  return getBrowserController().current();
}

export function isLightTheme() {
  return getTheme() === "light";
}

export function setLightTheme(enabled) {
  return getBrowserController().set(
    enabled ? "light" : "dark"
  );
}

export function syncTheme() {
  return getBrowserController().sync();
}