import type { getSessionResponse } from "@/api/__generated__/docz-api";
import type { Session } from "@/api/__generated__/docz-api.schemas";
import { SessionRequiredError } from "@/api/fetcher";
import { arr } from "@/lib/wire";

/*
 * Session classification (DESIGN-0003): the one place the session
 * query's raw states become auth-chrome meaning. Both consumers
 * (SessionMenu, /login) render from this, so the invariants live here:
 * "signed-out" only ever comes from a real 401, and every other
 * failure — the session gate's 503 included — is "unavailable"
 * (unknown, NOT signed out; nothing may treat it as a logout).
 */

export type SessionState =
  | { kind: "pending" }
  | { kind: "signed-in"; session: Session }
  /**
   * `provider === "none"`: auth is disabled (AUTH_PROVIDERS=none). There
   * is no identity to show, but what the session may do still counts.
   */
  | { kind: "anonymous"; scopes: readonly string[] }
  /** The API answered 401 — there really is no session. */
  | { kind: "signed-out" }
  /** 503 or any other failure — state unknown, never a logout. */
  | { kind: "unavailable" };

/** The slice of a `useGetSession()` result the classifier reads. */
interface SessionQueryLike {
  isPending: boolean;
  error: unknown;
  data: getSessionResponse | undefined;
}

export function classifySession(query: SessionQueryLike): SessionState {
  if (query.isPending) {
    return { kind: "pending" };
  }
  if (query.error !== null && query.error !== undefined) {
    return query.error instanceof SessionRequiredError
      ? { kind: "signed-out" }
      : { kind: "unavailable" };
  }
  if (query.data?.status === 200) {
    return query.data.data.provider === "none"
      ? { kind: "anonymous", scopes: arr(query.data.data.scopes) }
      : { kind: "signed-in", session: query.data.data };
  }
  // Settled, no error, yet no 200 envelope — nothing the contract
  // produces, so treat it as unknown rather than signed out.
  return { kind: "unavailable" };
}

/** The scope docz-api asks for on /api/v1/admin (DESIGN-0031 §7). */
const ADMIN_SCOPE = "docz:admin";

/**
 * Whether to draw the admin's parts of the site. It decides what is
 * shown and nothing else: docz-api checks the scope on every request.
 */
export function isAdmin(state: SessionState): boolean {
  switch (state.kind) {
    case "signed-in":
      return arr(state.session.scopes).includes(ADMIN_SCOPE);
    case "anonymous":
      return state.scopes.includes(ADMIN_SCOPE);
    default:
      return false;
  }
}
