import { useEffect, useRef } from "react";
import { useLocation } from "react-router";

/** How long a landing is held against the page settling under it. */
const SETTLE_MS = 3000;

/** What a reader does that means "leave the scroll position to me". */
const TAKEOVER = ["wheel", "touchstart", "keydown", "pointerdown"] as const;

/**
 * Scrolls to the element the URL's hash names once a document is drawn
 * (IMPL-0036 Phase 5). The browser does this itself for a page that
 * arrives whole; a document arrives after the route does, so a link to
 * one of its headings (from the rail of another page, an exported page,
 * or an old `?tab=` link's redirect) would otherwise open at the top.
 *
 * The page is still settling when the document first draws: the fonts
 * swap in and a diagram takes its height, and a heading far down moves
 * by more than a screen. So for a few seconds the landing is made again
 * whenever the page's height changes, until the reader scrolls, types,
 * or clicks. It jumps and does not glide: a glide over a long document
 * is slow, and one in flight is aimed at where the heading was.
 *
 * It lands once per document: a link followed inside the page changes
 * the hash too, and that scroll is the browser's own, smooth and already
 * under way.
 */
export function useScrollToHash(ready: boolean): void {
  const { hash, pathname } = useLocation();
  const landedFor = useRef<string | undefined>(undefined);
  useEffect(() => {
    if (!ready) {
      landedFor.current = undefined;
      return undefined;
    }
    if (landedFor.current === pathname) {
      return undefined;
    }
    landedFor.current = pathname;
    if (hash.length < 2) {
      return undefined;
    }
    let id = hash.slice(1);
    try {
      id = decodeURIComponent(id);
    } catch {
      // A malformed escape names no element; try the text as written.
    }
    const land = () => {
      document.getElementById(id)?.scrollIntoView({ behavior: "instant" });
    };
    land();
    if (typeof ResizeObserver === "undefined") {
      return undefined;
    }

    const observer = new ResizeObserver(land);
    const stop = () => {
      observer.disconnect();
      window.clearTimeout(timer);
      for (const event of TAKEOVER) {
        window.removeEventListener(event, stop);
      }
    };
    const timer = window.setTimeout(stop, SETTLE_MS);
    observer.observe(document.body);
    for (const event of TAKEOVER) {
      window.addEventListener(event, stop, { passive: true });
    }
    return stop;
  }, [ready, hash, pathname]);
}
