import { el } from "./dom.js";
import { postItem } from "./post.js";

export function createFeed(body, category) {

  let allPosts = [];
  let visible = 0;
  const STEP = 20;

  function renderMore() {

    if (visible >= allPosts.length) return;

    const next = allPosts.slice(visible, visible + STEP);

    for (const post of next) {
      body.appendChild(postItem(post, category));
    }

    visible += next.length;

    if (visible >= allPosts.length) {
      window.removeEventListener("scroll", onScroll);

      body.appendChild(
        el("div", {
          class: "feed-end",
          text: `End of posts • ${allPosts.length} loaded`
        })
      );
    }
  }

  function onScroll() {
    if (
      window.innerHeight + window.scrollY >=
      document.body.offsetHeight - 200
    ) {
      renderMore();
    }
  }

  function setPosts(posts) {

    window.removeEventListener(
      "scroll",
      onScroll
    );

    allPosts = posts;

    visible = 0;

    body.replaceChildren();

    if (!allPosts.length) {
      body.appendChild(
        el("p", {
          text: "No posts available."
        })
      );

      return;
    }

    renderMore();

    if (visible < allPosts.length) {
      window.addEventListener(
        "scroll",
        onScroll,
        { passive: true }
      );
    }
  }

  return {
    setPosts,
    appendNew(posts) {
       const merged = [
         ...posts,
         ...allPosts
       ];
      
       merged.sort((a, b) => b.time - a.time);
      
       setPosts(merged);
     },
    getPosts() {
      return allPosts;
    },
    cleanup() {
      window.removeEventListener("scroll", onScroll);
    }
  };
}