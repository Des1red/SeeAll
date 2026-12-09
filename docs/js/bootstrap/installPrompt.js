import { el } from "../components/dom.js";

/* =========================================
   STATE
========================================= */

let deferredPrompt = null;
let installedThisSession = false;
let prompting = false;
let initialized = false;

let refreshUI = () => {};

const standaloneMode = window.matchMedia(
  "(display-mode: standalone)"
);

/* =========================================
   PLATFORM DETECTION
========================================= */

function isInstalled() {
  return (
    installedThisSession ||
    standaloneMode.matches ||
    navigator.standalone === true
  );
}

function isAppleMobile() {
  return (
    /iPhone|iPad|iPod/i.test(navigator.userAgent) ||
    (
      navigator.platform === "MacIntel" &&
      navigator.maxTouchPoints > 1
    )
  );
}

/* =========================================
   BROWSER INSTALLATION EVENTS
========================================= */

window.addEventListener(
  "beforeinstallprompt",
  event => {
    event.preventDefault();

    deferredPrompt = event;
    installedThisSession = false;

    refreshUI();
  }
);

window.addEventListener("appinstalled", () => {
  deferredPrompt = null;
  installedThisSession = true;

  refreshUI();
});

standaloneMode.addEventListener("change", () => {
  refreshUI();
});

/* =========================================
   ICONS
========================================= */

const ICON_PATHS = {
  download: [
    "M12 3v12",
    "m7 10 5 5 5-5",
    "M5 16v4h14v-4"
  ],

  installed: [
    "M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0Z",
    "m8 12 3 3 5-6"
  ],

  chevron: [
    "m9 18 6-6-6-6"
  ],

  check: [
    "m5 12 4 4L19 6"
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
   MANUAL INSTALLATION INSTRUCTIONS
========================================= */

function createInstructions() {
  if (isAppleMobile()) {
    return [
      el("p", {
        class: "install-instructions-title",
        text: "Install from Safari"
      }),

      el("ol", null, [
        el("li", {
          text: "Open SeeAll in Safari."
        }),

        el("li", {
          text: "Tap the Share button."
        }),

        el("li", {
          text: "Select Add to Home Screen."
        }),

        el("li", {
          text:
            "Enable Open as Web App if available, " +
            "then tap Add."
        })
      ])
    ];
  }

  return [
    el("p", {
      class: "install-instructions-title",
      text: "Install from your browser"
    }),

    el("ol", null, [
      el("li", {
        text: "Open your browser menu."
      }),

      el("li", {
        text:
          "Look for Install SeeAll, Install app " +
          "or Add to Home Screen."
      }),

      el("li", {
        text: "Follow the installation instructions."
      })
    ]),

    el("p", {
      class: "install-instructions-note",

      text:
        "If installation is unavailable, your browser " +
        "may not support it or the app may already " +
        "be installed."
    })
  ];
}

/* =========================================
   INITIALIZATION
========================================= */

export function initInstallPrompt() {
  if (initialized) return;

  const slot = document.getElementById(
    "settings-install"
  );

  if (!slot) {
    console.error(
      "[install] Settings installation container not found."
    );

    return;
  }

  initialized = true;

  /* ---------- SECTION LABEL ---------- */

  const heading = el("div", {
    class: "settings-eyebrow",
    text: "Application"
  });

  /* ---------- INSTALLATION ROW ---------- */

  const leadingIcon = el("span", {
    class: "install-leading-icon"
  });

  const title = el("span", {
    class: "install-title"
  });

  const description = el("span", {
    class: "install-description"
  });

  const trailingIcon = el("span", {
    class: "install-trailing-icon"
  });

  const button = el(
    "button",
    {
      class: "settings-install-button",
      type: "button"
    },
    [
      leadingIcon,

      el(
        "span",
        { class: "install-label" },
        [
          title,
          description
        ]
      ),

      trailingIcon
    ]
  );

  /* ---------- MANUAL INSTRUCTIONS ---------- */

  const instructions = el(
    "div",
    {
      id: "install-instructions",
      class: "install-instructions"
    },
    createInstructions()
  );

  instructions.hidden = true;

  /* ---------- STATUS MESSAGE ---------- */

  const status = el("p", {
    class: "install-status-message",
    role: "status"
  });

  /* =========================================
     RENDER CURRENT STATE
  ========================================= */

  function refresh() {
    const installed = isInstalled();

    button.dataset.installed = String(installed);

    button.disabled = installed || prompting;

    leadingIcon.replaceChildren(
      icon(
        installed ? "installed" : "download",
        21
      )
    );

    trailingIcon.replaceChildren(
      icon(
        installed ? "check" : "chevron",
        16
      )
    );

    title.textContent = installed
      ? "SeeAll is installed"
      : "Install SeeAll";

    description.textContent = installed
      ? "Installation detected."
      : "Add SeeAll to your home screen.";

    if (installed || deferredPrompt) {
      instructions.hidden = true;

      button.removeAttribute("aria-expanded");
      button.removeAttribute("aria-controls");

    } else {
      button.setAttribute(
        "aria-controls",
        "install-instructions"
      );

      button.setAttribute(
        "aria-expanded",
        String(!instructions.hidden)
      );
    }

    if (installed) {
      status.textContent = "";
    }
  }

  /* =========================================
     HANDLE INSTALLATION
  ========================================= */

  button.addEventListener("click", async () => {
    if (isInstalled() || prompting) return;

    status.textContent = "";

    /* Manual installation fallback */

    if (!deferredPrompt) {
      instructions.hidden = !instructions.hidden;

      refresh();

      return;
    }

    /* Native browser installation */

    const prompt = deferredPrompt;

    deferredPrompt = null;
    prompting = true;

    instructions.hidden = true;

    try {
      await prompt.prompt();

      const choice = await prompt.userChoice;

      if (choice.outcome === "accepted") {
        status.textContent =
          "Installation requested.";

      } else {
        status.textContent =
          "Installation cancelled.";
      }

    } catch {
      status.textContent =
        "Unable to open the installation prompt.";

      instructions.hidden = false;

    } finally {
      prompting = false;

      refresh();
    }
  });

  /* =========================================
     MOUNT
  ========================================= */

  slot.replaceChildren(
    heading,
    button,
    instructions,
    status
  );

  refreshUI = refresh;

  refresh();
}