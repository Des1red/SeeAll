import { el } from "./dom.js";

import {
  trackLinkClick
} from "../analytics/tracker.js";

const dateFormatter = new Intl.DateTimeFormat(
  "en-GB",
  {
    dateStyle: "medium",
    timeStyle: "short"
  }
);

function stripEmojis(text) {
  return String(text ?? "")
    .replace(/\p{Extended_Pictographic}/gu, "")
    .trim();
}

function publicationTime(timestamp) {
  const date = new Date(Number(timestamp) * 1000);

  if (!Number.isFinite(date.getTime())) {
    return el("span", {
      class: "post-meta",
      text: "Publication time unavailable"
    });
  }

  return el("time", {
    class: "post-meta",

    datetime: date.toISOString(),

    text: dateFormatter.format(date)
  });
}

export function postItem(post, category) {
  const title = stripEmojis(post.title);

  const headlineLink = el("a", {
    href: post.url,

    target: "_blank",
    rel: "noopener noreferrer",

    text: title,

    onclick: event => {
      if (
        event.button === 0 &&
        !event.defaultPrevented
      ) {
        void trackLinkClick(post, category);
      }
    },

    onauxclick: event => {
      if (
        event.button === 1 &&
        !event.defaultPrevented
      ) {
        void trackLinkClick(post, category);
      }
    }
  });

  const content = el(
    "div",
    { class: "post-content" },
    [
      el("span", {
        class: "post-source",
        text: post.source
      }),

      el(
        "h2",
        { class: "post-title" },
        headlineLink
      ),

      publicationTime(post.time)
    ]
  );

  const children = [];

  if (post.image) {
    children.push(
      el("img", {
        class: "post-image",

        src: post.image,

        alt: "",

        loading: "lazy",
        decoding: "async",

        referrerpolicy: "no-referrer",

        onerror: event => {
          event.currentTarget.remove();
        }
      })
    );
  }

  children.push(content);

  return el(
    "article",
    { class: "post" },
    children
  );
}