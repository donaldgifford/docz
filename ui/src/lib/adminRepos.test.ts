import { describe, expect, it } from "vitest";

import type { AdminRepo } from "@/api/__generated__/docz-api.schemas";
import {
  actionFor,
  configUrl,
  isUnsettled,
  isWorking,
  needsAttention,
  parseFilter,
} from "@/lib/adminRepos";
import { DEMO_ADMIN_REPOS, DEMO_CHECKS } from "@/mocks/admin";

const { docs, site, moved, waiting, busy, widgets, secret } = DEMO_ADMIN_REPOS;
const NOW = Date.parse("2026-12-10T09:30:00Z");

describe("a repository's state", () => {
  it.each<[AdminRepo, boolean, string]>([
    [widgets, true, "Ingest"],
    [secret, true, "Retry"],
    [site, true, "Retry"],
    [moved, true, "Remove"],
    [docs, false, "Re-ingest"],
    [waiting, false, "Re-ingest"],
    [busy, false, "Ingest"],
  ])("$name: attention $1, action $2", (repo, attention, action) => {
    expect(needsAttention(repo)).toBe(attention);
    expect(actionFor(repo)).toBe(action);
  });
});

describe("isWorking", () => {
  it("is a queued or a running ingest", () => {
    expect(isWorking(waiting, NOW)).toBe(true);
    expect(isWorking(busy, NOW)).toBe(true);
    expect(isWorking(docs, NOW)).toBe(false);
  });

  it("stops believing one that has not moved for an hour", () => {
    expect(isWorking(waiting, NOW + 60 * 60 * 1000)).toBe(false);
  });
});

describe("isUnsettled", () => {
  it("is a running check or an ingest under way", () => {
    const { running, succeeded } = DEMO_CHECKS;
    expect(isUnsettled({ check: running, repos: [docs] }, NOW)).toBe(true);
    expect(isUnsettled({ check: null, repos: [waiting] }, NOW)).toBe(true);
    expect(isUnsettled({ check: succeeded, repos: [docs] }, NOW)).toBe(false);
    expect(isUnsettled({ check: null, repos: [] }, NOW)).toBe(false);
  });
});

describe("the URL's filter", () => {
  it.each([
    ["", "attention"],
    ["show=all", "all"],
    ["show=nonsense", "attention"],
  ])("%j reads as %s", (search, filter) => {
    expect(parseFilter(new URLSearchParams(search))).toBe(filter);
  });
});

it("links to the config on GitHub", () => {
  expect(configUrl(widgets)).toBe(
    "https://github.com/acme/widgets/blob/HEAD/.docz.yaml",
  );
});
