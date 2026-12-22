import test from "node:test";
import assert from "node:assert/strict";

import {
  shouldResetEditorialHero
} from "../js/components/editorialHero.js";

test("small scroll movement keeps the hero open", () => {
  assert.equal(
    shouldResetEditorialHero(100, 196),
    false
  );
});

test("scrolling further down resets the hero", () => {
  assert.equal(
    shouldResetEditorialHero(100, 197),
    true
  );
});

test("scrolling upward keeps the hero open", () => {
  assert.equal(
    shouldResetEditorialHero(200, 100),
    false
  );
});