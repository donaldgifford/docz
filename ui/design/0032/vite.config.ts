/*
 * The DESIGN-0032 mockup's dev server: the real app, with design/0032's
 * entry in place of src/main.tsx. Run from ui/:
 *
 *   VITE_API_MODE=msw bunx vite --config design/0032/vite.config.ts
 */
import { defineConfig, mergeConfig, type UserConfig } from "vite";

import base from "../../vite.config";

export default defineConfig((env) => {
  const resolved = (typeof base === "function" ? base(env) : base) as UserConfig;
  return mergeConfig(resolved, {
    // The snapshot script writes here while the page is open.
    server: { watch: { ignored: ["**/design/0032/snapshots/**"] } },
    plugins: [
      {
        name: "design-0032-entry",
        transformIndexHtml: (html: string) =>
          html.replace("/src/main.tsx", "/design/0032/main.tsx"),
      },
    ],
  });
});
