import test from "node:test";
import assert from "node:assert/strict";

import {
  getCurrentRoute,
  handleRouteClick,
  navigateTo,
  ROUTE_SELECTED_EVENT,
  scrollToTop
} from "../js/navigation.js";

function fakeWindow(hash) {
  const scrollCalls = [];
  const routeEvents = [];

  return {
    location: { hash },

    CustomEvent: class FakeCustomEvent {
      constructor(type, options = {}) {
        this.type = type;
        this.detail = options.detail;
      }
    },

    dispatchEvent(event) {
      routeEvents.push({
        type: event.type,
        detail: event.detail
      });

      return true;
    },

    scrollTo(options) {
      scrollCalls.push(options);
    },

    scrollCalls,
    routeEvents
  };
}

test("route selection emits the reset event", () => {
  const browser = fakeWindow("#tech");

  navigateTo("tech", browser);

  assert.deepEqual(browser.routeEvents, [
    {
      type: ROUTE_SELECTED_EVENT,
      detail: {
        route: "tech"
      }
    }
  ]);
});

function fakeClick(overrides = {}) {
  return {
    button: 0,
    defaultPrevented: false,

    ctrlKey: false,
    metaKey: false,
    shiftKey: false,
    altKey: false,

    prevented: false,

    preventDefault() {
      this.prevented = true;
    },

    ...overrides
  };
}

test("selected route scrolls to the top", () => {

  const browser = fakeWindow("#tech");

  const changed = navigateTo(
    "tech",
    browser
  );

  assert.equal(changed, false);
  assert.equal(browser.location.hash, "#tech");

  assert.deepEqual(
    browser.scrollCalls,
    [
      {
        top: 0,
        left: 0,
        behavior: "smooth"
      }
    ]
  );
});

test("different route changes the hash", () => {

  const browser = fakeWindow("#tech");

  const changed = navigateTo(
    "sports",
    browser
  );

  assert.equal(changed, true);
  assert.equal(
    browser.location.hash,
    "#sports"
  );

  // The resulting hashchange is responsible
  // for scrolling through the router.
  assert.equal(browser.scrollCalls.length, 0);
});

test("plain category click uses centralized navigation", () => {

  const browser = fakeWindow("#tech");
  const event = fakeClick();

  const handled = handleRouteClick(
    event,
    "finance",
    browser
  );

  assert.equal(handled, true);
  assert.equal(event.prevented, true);

  assert.equal(
    browser.location.hash,
    "#finance"
  );
});

test("modified click keeps native browser behavior", () => {

  const browser = fakeWindow("#tech");

  const event = fakeClick({
    ctrlKey: true
  });

  const handled = handleRouteClick(
    event,
    "finance",
    browser
  );

  assert.equal(handled, false);
  assert.equal(event.prevented, false);

  assert.equal(
    browser.location.hash,
    "#tech"
  );
});

test("invalid route is rejected", () => {

  const browser = fakeWindow("#tech");

  const changed = navigateTo(
    "unknown",
    browser
  );

  assert.equal(changed, false);
  assert.equal(
    browser.location.hash,
    "#tech"
  );
});

test("current route falls back safely", () => {

  assert.equal(
    getCurrentRoute({ hash: "#greece" }),
    "greece"
  );

  assert.equal(
    getCurrentRoute({ hash: "#unknown" }),
    "all"
  );
});

test("scrollToTop respects reduced motion", () => {
  const browser = fakeWindow("#all");

  browser.matchMedia = () => ({
    matches: true
  });

  scrollToTop(browser);

  assert.deepEqual(browser.scrollCalls, [
    {
      top: 0,
      left: 0,
      behavior: "auto"
    }
  ]);
});