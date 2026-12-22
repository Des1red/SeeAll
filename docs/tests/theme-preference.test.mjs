import test from "node:test";
import assert from "node:assert/strict";

import {
  THEME_COLORS,
  THEME_STORAGE_KEY,
  createThemeController
} from "../js/theme.js";

function setup(storedTheme = null) {

  const values = new Map();

  if (storedTheme !== null) {
    values.set(
      THEME_STORAGE_KEY,
      storedTheme
    );
  }

  const root = {
    dataset: {}
  };

  const meta = {
    value: null,

    setAttribute(name, value) {
      if (name === "content") {
        this.value = value;
      }
    }
  };

  const storage = {
    getItem(key) {
      return values.get(key) ?? null;
    },

    setItem(key, value) {
      values.set(key, String(value));
    }
  };

  return {
    controller: createThemeController({
      storage,
      root,
      themeColorMeta: meta
    }),

    values,
    root,
    meta
  };
}

test("dark theme is the default", () => {

  const state = setup();

  assert.equal(
    state.controller.init(),
    "dark"
  );

  assert.equal(
    state.root.dataset.theme,
    "dark"
  );

  assert.equal(
    state.meta.value,
    THEME_COLORS.dark
  );
});

test("stored light theme is restored", () => {

  const state = setup("light");

  assert.equal(
    state.controller.init(),
    "light"
  );

  assert.equal(
    state.root.dataset.theme,
    "light"
  );

  assert.equal(
    state.meta.value,
    THEME_COLORS.light
  );
});

test("theme selection is persisted", () => {

  const state = setup();

  state.controller.init();

  const result = state.controller.set(
    "light"
  );

  assert.deepEqual(result, {
    theme: "light",
    saved: true
  });

  assert.equal(
    state.values.get(THEME_STORAGE_KEY),
    "light"
  );

  assert.equal(
    state.root.dataset.theme,
    "light"
  );

  assert.equal(
    state.meta.value,
    THEME_COLORS.light
  );
});

test("theme toggle switches both ways", () => {

  const state = setup();

  state.controller.init();

  assert.equal(
    state.controller.toggle().theme,
    "light"
  );

  assert.equal(
    state.controller.toggle().theme,
    "dark"
  );
});

test("storage synchronization applies external changes", () => {

  const state = setup();

  state.controller.init();

  state.values.set(
    THEME_STORAGE_KEY,
    "light"
  );

  assert.equal(
    state.controller.sync(),
    "light"
  );

  assert.equal(
    state.root.dataset.theme,
    "light"
  );
});

test("blocked storage still applies the current theme", () => {

  const root = {
    dataset: {}
  };

  const controller = createThemeController({
    root,

    themeColorMeta: null,

    storage: {
      getItem() {
        throw new Error("Storage blocked");
      },

      setItem() {
        throw new Error("Storage blocked");
      }
    }
  });

  controller.init();

  const result = controller.set("light");

  assert.deepEqual(result, {
    theme: "light",
    saved: false
  });

  assert.equal(
    root.dataset.theme,
    "light"
  );
});