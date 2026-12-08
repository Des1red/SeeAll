/* =========================================
   CACHE CONFIGURATION
========================================= */

const CACHE_NAME = "seeall-v4.0";

const CORE_ASSETS = [

  /* Application */

  "./",
  "./index.html",
  "./manifest.json",

  /* Stylesheets */

  "./css/index.css",
  "./css/theme.css",
  "./css/fonts.css",
  "./css/reset.css",
  "./css/typography.css",
  "./css/layout.css",
  "./css/animations.css",

  /* Component stylesheets */

  "./css/components/sidebar.css",
  "./css/components/post.css",
  "./css/components/feed.css",
  "./css/components/loading.css",
  "./css/components/errors.css",
  "./css/components/install.css",
  "./css/components/privacy.css",

  /* Fonts */

  "./fonts/Inter.ttf",
  "./fonts/SourceSerif4.ttf",

  /* Branding */

  "./icons/wordmark-v2.png",
  "./icons/favicon-v2.png",
  "./icons/icon-192-v2.png",
  "./icons/icon-512-v2.png",
  "./icons/icon-maskable-512-v2.png",
  "./icons/apple-touch-icon-v2.png",

  /* Editorial imagery */

  "./images/editorial-hero.webp",

  /* JavaScript entry */

  "./js/main.js"
];

/* =========================================
   INSTALLATION
========================================= */

self.addEventListener("install", event => {

  event.waitUntil(
    (async () => {

      const cache = await caches.open(CACHE_NAME);

      await cache.addAll(CORE_ASSETS);

      await self.skipWaiting();

    })()
  );
});

/* =========================================
   ACTIVATION
========================================= */

self.addEventListener("activate", event => {

  event.waitUntil(
    (async () => {

      const keys = await caches.keys();

      await Promise.all(
        keys
          .filter(key =>
            key.startsWith("seeall-") &&
            key !== CACHE_NAME
          )
          .map(key => caches.delete(key))
      );

      await self.clients.claim();

    })()
  );
});

/* =========================================
   FETCH AND CACHE
========================================= */

async function fetchAndCache(request, cache) {

  const response = await fetch(request);

  if (
    response.ok &&
    response.type === "basic"
  ) {

    try {

      await cache.put(
        request,
        response.clone()
      );

    } catch {
      // Cache failures should not prevent
      // valid responses from being returned.
    }
  }

  return response;
}

/* =========================================
   NETWORK FIRST
========================================= */

async function networkFirst(request) {

  const cache = await caches.open(CACHE_NAME);

  try {

    return await fetchAndCache(
      request,
      cache
    );

  } catch (error) {

    const cached = await cache.match(request);

    if (cached) {
      return cached;
    }

    throw error;
  }
}

/* =========================================
   CACHE FIRST
========================================= */

async function cacheFirst(request) {

  const cache = await caches.open(CACHE_NAME);

  const cached = await cache.match(request);

  if (cached) {
    return cached;
  }

  return fetchAndCache(
    request,
    cache
  );
}

/* =========================================
   REQUEST HANDLING
========================================= */

self.addEventListener("fetch", event => {

  const request = event.request;

  /* Only cache GET requests */

  if (request.method !== "GET") {
    return;
  }

  const url = new URL(request.url);

  /* Ignore external resources */

  if (url.origin !== self.location.origin) {
    return;
  }

  /* Respect service worker scope */

  const scope = new URL(
    self.registration.scope
  );

  if (!url.pathname.startsWith(scope.pathname)) {
    return;
  }

  const relativePath = url.pathname.slice(
    scope.pathname.length
  );

  /* Never cache backend or analytics endpoints */

  if (
    /^(admin|analytics|news|config|ping)(\/|$)/
      .test(relativePath)
  ) {
    return;
  }

  /* Network first for application files */

  if (
    request.mode === "navigate" ||
    request.destination === "document" ||
    request.destination === "script" ||
    request.destination === "style" ||
    request.destination === "manifest"
  ) {

    event.respondWith(
      networkFirst(request)
    );

    return;
  }

  /* Cache first for static visual assets */

  if (
    request.destination === "font" ||
    request.destination === "image"
  ) {

    event.respondWith(
      cacheFirst(request)
    );
  }
});