/*
 * DESIGN-0032 mockup. The real app (shell, sidebar, MSW fixtures, the
 * markdown pipeline) with the document route swapped for a prototype of
 * the design's DocumentView, plus the exported page and the review page
 * as two routes outside the shell. A record, like design/mockup.html:
 * nothing here ships.
 */
import { QueryClientProvider } from "@tanstack/react-query";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { createBrowserRouter, RouterProvider, type RouteObject } from "react-router";

import "@fontsource-variable/ibm-plex-sans/wght.css";
import "@fontsource-variable/ibm-plex-sans/wght-italic.css";
import "@fontsource-variable/jetbrains-mono/wght.css";
import "@fontsource-variable/jetbrains-mono/wght-italic.css";
import "@fontsource-variable/source-serif-4/wght.css";
import "@fontsource-variable/source-serif-4/wght-italic.css";

import "./mock.css";

import { createQueryClient } from "@/app/query-client";
import { routes } from "@/app/router";
import { applyStoredMode } from "@/lib/appearance";

applyStoredMode();

const DOC = ":owner/:repo/:type/:docId";

/** The app's routes with the document route replaced. */
function swapDoc(list: RouteObject[]): RouteObject[] {
  return list.map((route) => {
    if (route.path === DOC) {
      return { path: DOC, lazy: () => import("./reader") };
    }
    return route.children === undefined
      ? route
      : ({ ...route, children: swapDoc(route.children) } as RouteObject);
  });
}

const router = createBrowserRouter([
  { path: "/mock/export", lazy: () => import("./export-page") },
  { path: "/mock/review", lazy: () => import("./review-page") },
  ...swapDoc(routes),
]);

async function bootstrap(): Promise<void> {
  const { worker } = await import("@/mocks/browser");
  await worker.start({ onUnhandledRequest: "bypass" });
  const root = document.getElementById("root");
  if (root === null) throw new Error("no #root");
  createRoot(root).render(
    <StrictMode>
      <QueryClientProvider client={createQueryClient()}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    </StrictMode>,
  );
}

void bootstrap();
