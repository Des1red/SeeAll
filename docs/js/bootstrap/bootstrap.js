import {
  renderSidebar
} from "../components/sidebar.js";

import { initRouter } from "../router.js";
import { initInstallPrompt } from "./installPrompt.js";

import {
  initAnalytics
} from "../analytics/tracker.js";

import {
  initAnalyticsConsent
} from "../analytics/consent.js";

function registerServiceWorker() {
  if (!("serviceWorker" in navigator)) return;

  const register = () => {
    navigator.serviceWorker
      .register("./service-worker.js")
      .then(reg => reg.update())
      .catch(err => {
        console.warn(
          "Service worker registration failed",
          err
        );
      });
  };

  if (document.readyState === "complete") {
    register();
  } else {
    window.addEventListener("load", register, {
      once: true
    });
  }
}

export function bootstrap() {

  renderSidebar();

  initAnalytics();
  initAnalyticsConsent();

  initRouter();
  
  registerServiceWorker();
  initInstallPrompt();
}