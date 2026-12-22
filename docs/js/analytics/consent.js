import { el } from "../components/dom.js";
import { getRoutes } from "../state.js";

import { STORAGE_KEYS } from "./analytics.js";

import {
  getAnalyticsConsent,
  setAnalyticsConsent,
  syncAnalyticsConsent,
  trackPageView
} from "./tracker.js";

import {
  THEME_STORAGE_KEY,
  isLightTheme,
  setLightTheme,
  syncTheme
} from "../theme.js";

let initialized = false;

/* =========================================
   ICONS
========================================= */

const ICON_PATHS = {
  settings: [
    "M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8Z",

    "M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.08A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.5-1H3a2 2 0 0 1 0-4h.08A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.5V3a2 2 0 0 1 4 0v.08A1.65 1.65 0 0 0 15 4.6a1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.08A1.65 1.65 0 0 0 19.4 15Z"
  ],

  close: [
    "M18 6 6 18",
    "M6 6l12 12"
  ],

  shield: [
    "M12 22s8-4 8-11V5l-8-3-8 3v6c0 7 8 11 8 11Z",
    "m9 12 2 2 4-4"
  ],

  fingerprint: [
    "M12 11c0 4-1 7-3 10",
    "M15 12c0 4-.5 7-2 10",
    "M9 10c0-2 1-3 3-3s3 1 3 3",
    "M6 11c0 4-.5 6-2 8",
    "M18 12c0 3-.4 6-1 8",
    "M6 8a6 6 0 0 1 12 0",
    "M3 11a9 9 0 0 1 18 0v3"
  ],

  chevron: [
    "m9 18 6-6-6-6"
  ],

  copy: [
    "M8 8h12v12H8z",
    "M16 8V4H4v12h4"
  ]
};

function icon(name, size = 18) {
  return el(
    "svg",
    {
      width: size,
      height: size,
      viewBox: "0 0 24 24",

      fill: "none",
      stroke: "currentColor",

      "stroke-width": "1.6",
      "stroke-linecap": "round",
      "stroke-linejoin": "round",

      "aria-hidden": "true",
      focusable: "false"
    },
    ICON_PATHS[name].map(d =>
      el("path", { d })
    )
  );
}

/* =========================================
   ANALYTICS IDENTITY
========================================= */

function getVisitorID() {
  try {
    return localStorage.getItem(
      STORAGE_KEYS.visitor
    );
  } catch {
    return null;
  }
}

function currentCategory() {
  const route = window.location.hash.slice(1);

  return getRoutes().includes(route)
    ? route
    : "daily";
}

/* =========================================
   EXPANDABLE SETTINGS SECTIONS
========================================= */

function settingsSection(title, iconName, content) {
  return el(
    "details",
    { class: "settings-section" },
    [
      el(
        "summary",
        { class: "settings-section-title" },
        [
          icon(iconName),

          el("span", {
            text: title
          }),

          icon("chevron", 15)
        ]
      ),

      el(
        "div",
        { class: "settings-section-content" },
        content
      )
    ]
  );
}

/* =========================================
   INITIALIZATION
========================================= */

export function initAnalyticsConsent() {
  if (initialized) return;

  const slot = document.getElementById(
    "masthead-settings"
  );

  if (!slot) {
    console.error(
      "[settings] Masthead settings container not found."
    );

    return;
  }

  initialized = true;

  /* ---------- SETTINGS BUTTON ---------- */

  const settingsButton = el(
    "button",
    {
      id: "analytics-settings",

      type: "button",

      title: "Settings",
      "aria-label": "Settings",
      "aria-controls": "analytics-consent",
      "aria-expanded": "false"
    },
    icon("settings", 21)
  );

  /* ---------- PANEL HEADER ---------- */

  const closeButton = el(
    "button",
    {
      class: "settings-close",

      type: "button",
      "aria-label": "Close settings"
    },
    icon("close", 19)
  );

  const header = el(
    "div",
    { class: "settings-header" },
    [
      el("h2", {
        id: "settings-title",
        text: "Settings"
      }),

      closeButton
    ]
  );

  /* ---------- APPEARANCE ---------- */

  const themeStatus = el("span", {
    class: "settings-status",
    "aria-live": "polite"
  });

  const themeToggle = el(
    "button",
    {
      class: "settings-switch",

      type: "button",
      role: "switch",

      "aria-label": "Light theme",
      "aria-describedby":
        "settings-theme-description",

      "aria-checked": "false"
    },
    el("span", {
      class: "settings-switch-thumb"
    })
  );

  const themeRow = el(
    "div",
    { class: "settings-toggle-row" },
    [
      el(
        "div",
        { class: "settings-toggle-label" },
        [
          el("span", {
            class: "settings-label",
            text: "Light theme"
          }),

          themeStatus
        ]
      ),

      themeToggle
    ]
  );

  const themeDescription = el("p", {
    id: "settings-theme-description",

    class: "settings-description",

    text:
      "Use SeeAll with a lighter editorial palette. " +
      "Your preference is stored in this browser."
  });

  /* ---------- ANALYTICS TOGGLE ---------- */

  const status = el("span", {
    class: "settings-status",
    "aria-live": "polite"
  });

  const toggle = el(
    "button",
    {
      class: "settings-switch",

      type: "button",
      role: "switch",

      "aria-label": "Usage analytics",
      "aria-describedby": "settings-analytics-description",

      "aria-checked": "false"
    },
    el("span", {
      class: "settings-switch-thumb"
    })
  );

  const analyticsRow = el(
    "div",
    { class: "settings-toggle-row" },
    [
      el(
        "div",
        { class: "settings-toggle-label" },
        [
          el("span", {
            class: "settings-label",
            text: "Usage analytics"
          }),

          status
        ]
      ),

      toggle
    ]
  );

  const analyticsDescription = el("p", {
    id: "settings-analytics-description",

    class: "settings-description",

    text:
      "Help improve SeeAll by allowing us to collect " +
      "page views, article clicks and session activity " +
      "using a random browser identifier. Analytics " +
      "is optional and can be disabled at any time."
  });

  /* ---------- PRIVACY INFORMATION ---------- */

  const privacySection = settingsSection(
    "Privacy information",
    "shield",
    [
      el("p", {
        text:
          "SeeAll uses optional first-party analytics " +
          "to understand how the application is used."
      }),

      el("p", {
        text:
          "When enabled, we collect category visits, " +
          "article clicks, session activity and timestamps."
      }),

      el("p", {
        text:
          "A randomly generated browser identifier " +
          "allows us to distinguish new and returning visitors. " +
          "This data is pseudonymous, not fully anonymous."
      }),

      el("p", {
        text:
          "Analytics events are retained for 365 days. " +
          "Visitor and session records are retained while " +
          "associated analytics events remain."
      }),

      el("p", {
        text:
          "Disabling analytics stops future collection " +
          "and removes the locally stored tracking identifiers. " +
          "Previously collected records remain subject " +
          "to retention and deletion."
      }),

      el("p", {
        text:
          "If you want to request deletion of existing records, " +
          "save your analytics identifier before disabling analytics."
      })
    ]
  );

  /* ---------- VISITOR IDENTIFIER ---------- */

  const visitorCode = el("code", {
    class: "settings-identifier",

    text: "No active analytics identifier"
  });

  const copyButton = el(
    "button",
    {
      class: "settings-copy",

      type: "button"
    },
    [
      icon("copy", 15),

      el("span", {
        text: "Copy identifier"
      })
    ]
  );

  const copyStatus = el("p", {
    class: "settings-copy-status",

    role: "status"
  });

  const identitySection = settingsSection(
    "Analytics identifier",
    "fingerprint",
    [
      el("p", {
        text:
          "Your randomly generated analytics identifier " +
          "is stored locally in this browser."
      }),

      visitorCode,
      copyButton,
      copyStatus
    ]
  );

/* ---------- SETTINGS PANEL ---------- */

const panel = el(
  "section",
  {
    id: "analytics-consent",

    role: "region",
    "aria-labelledby": "settings-title"
  },
  [
    header,

    /* Application installation */

    el("div", {
      id: "settings-install"
    }),

    /* Appearance */

    el("div", {
      class: "settings-eyebrow",
      text: "Appearance"
    }),

    themeRow,
    themeDescription,

    /* Privacy and analytics */

    el("div", {
      class: "settings-eyebrow",
      text: "Privacy & Analytics"
    }),

    analyticsRow,
    analyticsDescription,

    privacySection,
    identitySection,

    el("footer", {
      class: "settings-footer",

      text:
        "SeeAll · A wider perspective on a changing world."
    })
  ]
);
panel.hidden = true;
  function refreshTheme() {
    const light = isLightTheme();

    themeToggle.setAttribute(
      "aria-checked",
      String(light)
    );

    themeStatus.textContent =
      light ? "Light" : "Dark";

    themeStatus.dataset.enabled =
      String(light);
  }
  /* =========================================
     STATE MANAGEMENT
  ========================================= */

  function refresh() {
    refreshTheme();
    const consent = getAnalyticsConsent();

    const enabled = consent === "granted";

    privacyNotice.hidden =
      consent !== null ||
      !panel.hidden;

    toggle.setAttribute(
      "aria-checked",
      String(enabled)
    );

    status.textContent =
      enabled ? "Enabled" : "Disabled";

    status.dataset.enabled = String(enabled);

    const visitorID = enabled
      ? getVisitorID()
      : null;

    visitorCode.textContent =
      visitorID ?? "No active analytics identifier";

    copyButton.disabled = !visitorID;

    copyStatus.textContent = "";
  }

  function show() {
    panel.hidden = false;

    settingsButton.setAttribute(
      "aria-expanded",
      "true"
    );

    refresh();
  }

  /* =========================================
   FIRST-VISIT PRIVACY NOTICE
  ========================================= */

  const noticeStatus = el("p", {
    class: "privacy-notice-status",
    role: "status"
  });

  const privacyNotice = el(
    "section",
    {
      id: "privacy-notice",

      role: "region",
      "aria-labelledby": "privacy-notice-title"
    },
    [
      el(
        "div",
        { class: "privacy-notice-header" },
        [
          icon("shield", 20),

          el("h2", {
            id: "privacy-notice-title",
            text: "Your privacy matters"
          }),

          el(
            "button",
            {
              class: "privacy-notice-close",

              type: "button",

              "aria-label":
                "Dismiss notice and keep analytics disabled",

              onclick: () => setPreference(false)
            },
            icon("close", 18)
          )
        ]
      ),

      el("p", {
        class: "privacy-notice-description",

        text:
          "SeeAll uses optional analytics to collect " +
          "page views, article clicks and session activity " +
          "using a random browser identifier. Analytics " +
          "events are retained for 365 days. You can " +
          "change your preference at any time in Settings."
      }),

      el(
        "div",
        { class: "privacy-notice-actions" },
        [
          el("button", {
            type: "button",

            text: "Keep disabled",

            onclick: () => setPreference(false)
          }),

          el("button", {
            type: "button",

            text: "Enable analytics",

            onclick: () => setPreference(true)
          })
        ]
      ),

      el("button", {
        type: "button",

        class: "privacy-notice-information",

        text: "Privacy information",

        onclick: () => {
          privacySection.open = true;

          show();

          privacySection
            .querySelector("summary")
            ?.focus();
        }
      }),

      noticeStatus
    ]
  );

  privacyNotice.hidden = true;

  function hide(restoreFocus = false) {
    panel.hidden = true;

    settingsButton.setAttribute(
      "aria-expanded",
      "false"
    );

    refresh();

    if (restoreFocus) {
      settingsButton.focus();
    }
  }

  function setPreference(next) {
    const wasEnabled =
      getAnalyticsConsent() === "granted";

    const saved = setAnalyticsConsent(next);

    refresh();

    if (!saved) {
      const message =
        "Unable to save analytics preference.";

      status.textContent = message;
      noticeStatus.textContent = message;

      return;
    }

    noticeStatus.textContent = "";

    if (
      next &&
      !wasEnabled &&
      getAnalyticsConsent() === "granted"
    ) {
      Promise.resolve(
        trackPageView(currentCategory())
      ).then(refresh, refresh);
    }
  }

  /* =========================================
     EVENT HANDLERS
  ========================================= */
  themeToggle.addEventListener(
    "click",
    () => {
      const result = setLightTheme(
        !isLightTheme()
      );

      refreshTheme();

      if (!result.saved) {
        themeStatus.textContent =
          "Applied for this session";
      }
    }
  );
  settingsButton.addEventListener("click", () => {
    if (panel.hidden) {
      show();
    } else {
      hide();
    }
  });

  closeButton.addEventListener("click", () => {
    hide(true);
  });

  toggle.addEventListener("click", () => {
    const enabled =
      getAnalyticsConsent() === "granted";

    setPreference(!enabled);
  });

  copyButton.addEventListener("click", async () => {
    if (getAnalyticsConsent() !== "granted") {
      refresh();
      return;
    }

    const visitorID = getVisitorID();

    if (!visitorID) return;

    try {
      await navigator.clipboard.writeText(visitorID);

      copyStatus.textContent = "Identifier copied.";
    } catch {
      copyStatus.textContent =
        "Select and copy the identifier manually.";
    }
  });

  /* ---------- CLOSE ON OUTSIDE CLICK ---------- */

  document.addEventListener("click", event => {

    if (panel.hidden) return;

    if (
      panel.contains(event.target) ||
      settingsButton.contains(event.target) ||
      privacyNotice.contains(event.target)
    ) {
      return;
    }

    hide();
  });

  /* ---------- KEYBOARD SUPPORT ---------- */

  document.addEventListener("keydown", event => {
    if (
      event.key === "Escape" &&
      !panel.hidden
    ) {
      hide(true);
    }
  });

  /* ---------- CROSS-TAB SYNCHRONIZATION ---------- */

  window.addEventListener(
    "storage",
    event => {

      if (
        event.key === THEME_STORAGE_KEY ||
        event.key === null
      ) {
        syncTheme();
        refreshTheme();
      }

      if (
        event.key === STORAGE_KEYS.consent ||
        event.key === null
      ) {
        syncAnalyticsConsent();
        refresh();

        return;
      }

      if (
        event.key === STORAGE_KEYS.visitor
      ) {
        refresh();
      }
    }
  );

  /* =========================================
     MOUNT COMPONENTS
  ========================================= */

  slot.appendChild(settingsButton);

  document.body.append(panel, privacyNotice);

  refresh();
}