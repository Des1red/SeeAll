import {
  ROUTE_SELECTED_EVENT
} from "../navigation.js";

const SCROLL_RESET_DISTANCE = 96;

export function shouldResetEditorialHero(
  openedAt,
  currentScrollY
) {
  return (
    currentScrollY >
    openedAt + SCROLL_RESET_DISTANCE
  );
}

function textElement(
  documentObject,
  tag,
  className,
  text
) {
  const element =
    documentObject.createElement(tag);

  element.className = className;
  element.textContent = text;

  return element;
}

export function createEditorialHero(
  browserWindow = window,
  documentObject = document
) {
  const hero =
    documentObject.createElement("section");

  hero.className = "editorial-hero";
  hero.setAttribute(
    "aria-label",
    "SeeAll introduction"
  );

  const card =
    documentObject.createElement("div");

  card.className = "editorial-card";

  /* Front */

  const front =
    documentObject.createElement("div");

  front.className =
    "editorial-face editorial-front";

  const frontContent =
    documentObject.createElement("div");

  frontContent.className = "editorial-content";

  frontContent.append(
    textElement(
      documentObject,
      "span",
      "editorial-eyebrow",
      "The Daily Edition"
    ),
    textElement(
      documentObject,
      "h1",
      "editorial-title",
      "A Wider Perspective on a Changing World"
    ),
    textElement(
      documentObject,
      "span",
      "editorial-action",
      "About SeeAll"
    )
  );

  front.appendChild(frontContent);

  /* Back */

  const back =
    documentObject.createElement("div");

  back.className =
    "editorial-face editorial-back";

  back.setAttribute("aria-hidden", "true");

  const backContent =
    documentObject.createElement("div");

  backContent.className =
    "editorial-content editorial-back-content";

  backContent.append(
    textElement(
      documentObject,
      "span",
      "editorial-eyebrow",
      "About SeeAll"
    ),
    textElement(
      documentObject,
      "h2",
      "editorial-back-title",
      "News and discussions, brought together."
    ),
    textElement(
      documentObject,
      "p",
      "editorial-description",
      "SeeAll brings news and forum discussions from multiple sources into one focused feed. Browse by topic, follow what is changing, and open the original source for the full story."
    ),
    textElement(
      documentObject,
      "span",
      "editorial-action",
      "Return to the edition"
    )
  );

  back.appendChild(backContent);

  card.append(front, back);

  /* Full-card accessible control */

  const toggle =
    documentObject.createElement("button");

  toggle.type = "button";
  toggle.className = "editorial-toggle";

  toggle.setAttribute(
    "aria-label",
    "Learn about SeeAll"
  );

  toggle.setAttribute(
    "aria-pressed",
    "false"
  );

  toggle.title = "About SeeAll";

  hero.append(card, toggle);

  let flipped = false;
  let openedAt = 0;

  function removeResetListeners() {
    browserWindow.removeEventListener(
      "scroll",
      handleScroll
    );

    browserWindow.removeEventListener(
      ROUTE_SELECTED_EVENT,
      resetHero
    );

    browserWindow.removeEventListener(
      "hashchange",
      resetHero
    );
  }

  function addResetListeners() {
    browserWindow.addEventListener(
      "scroll",
      handleScroll,
      { passive: true }
    );

    browserWindow.addEventListener(
      ROUTE_SELECTED_EVENT,
      resetHero
    );

    browserWindow.addEventListener(
      "hashchange",
      resetHero
    );
  }

  function setFlipped(nextFlipped) {
    if (flipped === nextFlipped) {
      return;
    }

    flipped = nextFlipped;

    hero.classList.toggle(
      "is-flipped",
      flipped
    );

    toggle.setAttribute(
      "aria-pressed",
      String(flipped)
    );

    toggle.setAttribute(
      "aria-label",
      flipped
        ? "Return to the SeeAll edition"
        : "Learn about SeeAll"
    );

    toggle.title = flipped
      ? "Return to the edition"
      : "About SeeAll";

    front.setAttribute(
      "aria-hidden",
      String(flipped)
    );

    back.setAttribute(
      "aria-hidden",
      String(!flipped)
    );

    removeResetListeners();

    if (flipped) {
      openedAt =
        Number(browserWindow.scrollY) || 0;

      addResetListeners();
    }
  }

  function resetHero() {
    setFlipped(false);
  }

  function handleScroll() {
    const currentScrollY =
      Number(browserWindow.scrollY) || 0;

    if (
      shouldResetEditorialHero(
        openedAt,
        currentScrollY
      )
    ) {
      resetHero();
    }
  }

  toggle.addEventListener("click", () => {
    setFlipped(!flipped);
  });

  return hero;
}