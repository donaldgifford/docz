import { describe, expect, it } from "vitest";

import type { getSessionResponse } from "@/api/__generated__/docz-api";
import type { Session } from "@/api/__generated__/docz-api.schemas";
import { SessionRequiredError, SessionUnavailableError } from "@/api/fetcher";
import { classifySession, isAdmin } from "@/lib/session";

const URL = "/api/v1/auth/session";

function ok(data: getSessionResponse["data"]): getSessionResponse {
  return { data, status: 200, headers: new Headers() } as getSessionResponse;
}

describe("classifySession", () => {
  it("pending query → pending", () => {
    expect(
      classifySession({ isPending: true, error: null, data: undefined }),
    ).toEqual({ kind: "pending" });
  });

  it("200 with a github identity → signed-in carrying the session", () => {
    const session: Session = {
      provider: "github",
      subject: "12345",
      via: "cookie",
      scopes: ["public:read"],
      login: "donaldgifford",
    };
    expect(
      classifySession({ isPending: false, error: null, data: ok(session) }),
    ).toEqual({ kind: "signed-in", session });
  });

  it('200 with provider "none" → anonymous (auth disabled)', () => {
    expect(
      classifySession({
        isPending: false,
        error: null,
        data: ok({
          provider: "none",
          subject: "anonymous",
          via: "anonymous",
          scopes: ["docz:admin"],
          login: "anonymous",
        }),
      }),
    ).toEqual({ kind: "anonymous", scopes: ["docz:admin"] });
  });

  it("401 (SessionRequiredError) → signed-out", () => {
    expect(
      classifySession({
        isPending: false,
        error: new SessionRequiredError("session required", URL),
        data: undefined,
      }),
    ).toEqual({ kind: "signed-out" });
  });

  it("503 (SessionUnavailableError) → unavailable, never signed-out", () => {
    expect(
      classifySession({
        isPending: false,
        error: new SessionUnavailableError("session unavailable", URL),
        data: undefined,
      }),
    ).toEqual({ kind: "unavailable" });
  });

  it("generic network failure → unavailable", () => {
    expect(
      classifySession({
        isPending: false,
        error: new TypeError("Failed to fetch"),
        data: undefined,
      }),
    ).toEqual({ kind: "unavailable" });
  });
});

describe("isAdmin", () => {
  const session: Session = {
    provider: "github",
    subject: "1",
    via: "cookie",
    scopes: ["public:read", "docz:admin"],
  };

  it("is a session that holds the scope, with a login or without", () => {
    expect(isAdmin({ kind: "signed-in", session })).toBe(true);
    expect(isAdmin({ kind: "anonymous", scopes: ["docz:admin"] })).toBe(true);
  });

  it("is nobody else", () => {
    const reader = { ...session, scopes: ["public:read"] };
    expect(isAdmin({ kind: "signed-in", session: reader })).toBe(false);
    expect(isAdmin({ kind: "anonymous", scopes: [] })).toBe(false);
    expect(isAdmin({ kind: "pending" })).toBe(false);
    expect(isAdmin({ kind: "signed-out" })).toBe(false);
    expect(isAdmin({ kind: "unavailable" })).toBe(false);
  });
});
