/*
 * Custom fetch mutator for the orval-generated client, and the typed
 * errors the rest of the app matches on. Same-origin by design: docz-api
 * serves no CORS headers, and auth is its httpOnly docz_session cookie —
 * the site never sees or stores a token.
 */

/** docz-api error envelope: `{ "error": "human-readable message" }`. */
interface ErrorEnvelope {
  error: string;
}

export class ApiError extends Error {
  readonly status: number;
  readonly url: string;

  constructor(message: string, status: number, url: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.url = url;
  }
}

/** 401 — no valid docz_session cookie; UI shows the session panel. */
export class SessionRequiredError extends ApiError {
  constructor(message: string, url: string) {
    super(message, 401, url);
    this.name = "SessionRequiredError";
  }
}

/**
 * 400 — a malformed query parameter (spec 1.5.0). Today the only one
 * is an unrecognized `sort` on searchDocs, which the generated union
 * types make unreachable from our own code — so in practice this means
 * a hand-edited URL. A stable answer, never transient: do not retry.
 */
export class BadRequestError extends ApiError {
  constructor(message: string, url: string) {
    super(message, 400, url);
    this.name = "BadRequestError";
  }
}

/**
 * 403 — there is a session, and it may not do this. Signing in again
 * gives the same answer, so nothing may redirect to /login on it, and
 * it is not retried.
 */
export class ForbiddenError extends ApiError {
  constructor(message: string, url: string) {
    super(message, 403, url);
    this.name = "ForbiddenError";
  }
}

/** 404 — also how docz-api hides repos the session can't access. */
export class NotFoundError extends ApiError {
  constructor(message: string, url: string) {
    super(message, 404, url);
    this.name = "NotFoundError";
  }
}

/**
 * 503 — the session gate couldn't reach its backend (docz-api spec
 * 1.2.1). Transient and NEVER a logout: the session state is unknown,
 * not absent, so nothing may redirect to /login or clear auth chrome
 * on this error.
 */
export class SessionUnavailableError extends ApiError {
  constructor(message: string, url: string) {
    super(message, 503, url);
    this.name = "SessionUnavailableError";
  }
}

function isErrorEnvelope(value: unknown): value is ErrorEnvelope {
  return (
    typeof value === "object" &&
    value !== null &&
    "error" in value &&
    typeof value.error === "string"
  );
}

async function toApiError(response: Response, url: string): Promise<ApiError> {
  let message = `${String(response.status)} ${response.statusText}`;
  try {
    const body: unknown = await response.json();
    if (isErrorEnvelope(body)) {
      message = body.error;
    }
  } catch {
    // Non-JSON error body — keep the status-line message.
  }

  switch (response.status) {
    case 400:
      return new BadRequestError(message, url);
    case 401:
      return new SessionRequiredError(message, url);
    case 403:
      return new ForbiddenError(message, url);
    case 404:
      return new NotFoundError(message, url);
    case 503:
      return new SessionUnavailableError(message, url);
    default:
      return new ApiError(message, response.status, url);
  }
}

export async function fetcher<T>(
  url: string,
  options?: RequestInit,
): Promise<T> {
  // The generated client passes same-origin paths ("/api/v1/…"). In the
  // browser that's already absolute enough; under jsdom (tests) Node's
  // fetch rejects relative URLs, so resolve against the window origin.
  const resolvedUrl =
    url.startsWith("/") && typeof window !== "undefined"
      ? new URL(url, window.location.origin).toString()
      : url;

  // Headers may arrive as a Headers instance, entries array, or record —
  // normalize instead of spreading (spreading a Headers yields indices).
  const headers = new Headers(options?.headers);
  if (!headers.has("Accept")) {
    headers.set("Accept", "application/json");
  }

  const response = await fetch(resolvedUrl, {
    credentials: "same-origin",
    ...options,
    headers,
  });

  if (!response.ok) {
    throw await toApiError(response, url);
  }

  // Orval's fetch client types responses as an envelope of the parsed
  // body plus status/headers — the mutator is responsible for building
  // it. Errors never reach this shape; they throw above.
  const text = response.status === 204 ? "" : await response.text();
  const data: unknown = text === "" ? undefined : JSON.parse(text);
  return {
    data,
    status: response.status,
    headers: response.headers,
  } as T;
}

export default fetcher;
