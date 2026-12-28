# Deploying docz-api

A reference single-host deployment: the `docz-api` service plus Postgres, Redis,
and Meilisearch on a private Docker network. For local development of the
service itself, use the repo-root `compose.yaml` (dependencies only) with
`just run`.

## Layout

- `compose.yaml` — the full production-shaped stack (service + three
  dependencies).
- `compose.local.yaml` — the **local environment**: the same stack built from
  the working tree plus an ngrok webhook tunnel, driven by `just local-up`; see
  [DEVELOPMENT.md](../DEVELOPMENT.md#full-local-environment-just-local-up).
- `compose.monitoring.yaml` — the **local observability stack** (prometheus,
  grafana, jaeger, loki, otel-collector, alloy; keycloak behind
  `--profile auth`), driven by `just monitor-up`. Backends only — pair it with
  the app from `just run` or `just local-up`; see
  [DEVELOPMENT.md](../DEVELOPMENT.md#local-monitoring-stack-just-monitor-up).
- `dev/` — config mounted by `compose.monitoring.yaml`: `prometheus/`,
  `grafana/provisioning/` (datasources + the docz-api overview dashboard),
  `otel/otel-collector.yaml`, `alloy/config.alloy`, and `keycloak/` (the seeded
  `docz-api` realm import).
- `.env.production.example` — configuration template; copy to `.env.production`
  (gitignored) and fill in from your secret manager.
- `.env.local.example` — the local environment's template; copy to `.env.local`
  (gitignored).
- `secrets/github-app.pem` — the GitHub App private key, mounted into the
  service as a Docker secret (gitignored; you create it; shared by both stacks).

## Bring-up

```sh
cd deploy
cp .env.production.example .env.production      # then fill in real values
mkdir -p secrets && cp /path/to/your/app.pem secrets/github-app.pem
docker compose up -d --build
docker compose ps
```

The service applies database migrations automatically on startup, so there is no
separate migration step.

## First setup: get ingest working before login

A first deploy has to get two independent credential sets right at once — the
GitHub App and a login provider — and a failure in either looks identical from
the outside: no docs. Start with login turned off so the only thing that can be
wrong is the GitHub App.

Set `AUTH_PROVIDERS=none` in `.env.production` and leave `SESSION_SECRET`,
`AUTH_REDIRECT_BASE`, and every `*_CLIENT_ID`/`*_CLIENT_SECRET` unset. The
service boots, logs a warning that auth is disabled, serves every request as a
synthetic anonymous identity, and mounts no `/auth/login` or `/auth/callback`
route. `"none"` must be the only entry — pairing it with a real provider is a
config error, not a precedence rule.

Now verify ingestion end to end:

```sh
docker compose logs -f docz-api        # expect one "github app authenticated" line
curl -s localhost:8080/readyz          # postgres, redis, meilisearch all ok
curl -s localhost:8080/api/v1/repos    # your onboarded repos, no cookie needed
```

**This leaves the read API open to anyone who can reach it, and makes every
one of them an admin** (see
[Admins](#admins-and-repositories-that-were-missed)). Use it on a
private network or a local stack, never on a public endpoint.

When ingestion is proven, add login: set `AUTH_PROVIDERS` to your provider(s),
fill in `SESSION_SECRET`, `AUTH_REDIRECT_BASE`, and that provider's credentials
per the sections below, and redeploy. Nothing else changes — the API surface,
routes, and response shapes are identical in both modes, so a docz-site pointed
at a none-mode API keeps working unmodified once login is on.

## Configuration and secrets

All configuration is read from the environment. `compose.yaml` loads
`.env.production` as the service's env store; source that file from your secret
manager (SOPS, Vault, 1Password, ...) rather than committing it.

`compose.yaml` overrides the networking values (`DATABASE_URL`, `REDIS_URL`,
`MEILI_HOST`) so the service reaches its dependencies by their compose service
names, and delivers the GitHub App private key as a mounted secret file
(`GITHUB_APP_PRIVATE_KEY=/run/secrets/github_app_key`). Everything else —
webhook secret, session secret, OAuth/OIDC credentials, Meili key — comes from
`.env.production`.

The MCP server and docz-api's own OAuth issuer (DESIGN-0023) are off unless
`MCP_ENABLED=true`. Then `OAUTH_SIGNING_KEY` (an EC P-256 PEM, body or path,
made with `openssl ecparam -name prime256v1 -genkey -noout`) and
`DOCZ_SITE_URL` (where consent happens) are required with a login provider,
`OAUTH_ISSUER` defaults to `AUTH_REDIRECT_BASE`, and `OAUTH_TRUSTED_ISSUERS`
lists the external issuers (Keycloak, Okta, OpenBao) whose JWTs are accepted.
The issuers' tokens are accepted on `/api/v1` with MCP off too, and then
`OAUTH_ISSUER` must be an `https` origin, since it gives their audience.
`AUTHZ_SCOPE_MAP` maps IdP groups or logins to scopes beyond `public:read`
and applies whether or not MCP is on; `MCP_RATE_LIMIT`, `OAUTH_ACCESS_TTL`,
`OAUTH_REFRESH_TTL`, and `AUTHZ_CACHE_TTL` have defaults. See `.env.example`.

## Admins, and repositories that were missed

A repository added to the GitHub App before it had a `.docz.yaml` can be
missed. The admin endpoints (`/api/v1/admin/repos`, and docz-site's
`/admin/repos`) show every repository with a docz config and where its ingest
stands, look for missed ones when asked, and ingest, re-ingest, or remove them.
They need the scope `docz:admin`:

```sh
AUTHZ_SCOPE_MAP=keycloak:group:docz-admins=docz:admin;github:login:octocat=docz:admin
```

- **Nobody is an admin by default**, and the page is not linked for anyone else.
- **Under `AUTH_PROVIDERS=none` everyone is.** Anyone who can reach such a
  server can see the names of its private docz repositories, start ingests, and
  remove a repository the App can no longer see.
- docz-api never puts `docz:admin` in a token it issues, so approving an MCP
  client cannot make it an admin. A token from an issuer in
  `OAUTH_TRUSTED_ISSUERS` that carries the scope is accepted, with MCP on or
  off, which is how a script starts a check:

```sh
curl -X POST -H "Authorization: Bearer $TOKEN" https://docz.example.com/api/v1/admin/repos/check
```

A check only looks. Nothing is ingested or removed on a schedule, and a check
runs only when someone asks for one.

[RUNBOOK-0005](../../docs/runbook/0005-find-and-ingest-missed-repositories.md)
walks through the page, the same with `curl`, and what each reason means.
`docz-api -onboard owner/name@<installationID>` still works, and is for when
nobody can sign in.

## GitHub App setup (ingestion)

docz-api ingests repos as a **GitHub App**: install-driven onboarding, HMAC
webhooks, and content fetches over the Git Trees API with short-lived
installation tokens. Create one under _Settings → Developer settings → GitHub
Apps → New GitHub App_ (org or user account both work).

### App configuration

| Setting              | Value                                                            |
| -------------------- | ---------------------------------------------------------------- |
| Homepage URL         | Anything (e.g. this repo).                                       |
| Webhook URL          | `https://<your-host>/webhooks/github`                            |
| Webhook content type | `application/json`                                               |
| Webhook secret       | A strong random value — the same one as `GITHUB_WEBHOOK_SECRET`. |
| SSL verification     | Enabled.                                                         |
| Where installable    | "Only on this account" is fine for a homelab.                    |

The webhook receiver authenticates by HMAC-SHA256 over the raw body
(constant-time compare, fails closed), so the endpoint itself can be public; no
session or extra auth applies to `/webhooks/github`.

For **local development** the webhook URL can be an ngrok tunnel to your machine
— `just dev-tunnel` prints it; see
[DEVELOPMENT.md](../DEVELOPMENT.md#receiving-github-webhooks-locally-ngrok).

For a **Kubernetes / homelab** deployment with the `docz` chart
(`charts/docz`), GitHub needs a public path to the API's `/webhooks/github`.
Give it one through `api.ingress` or `api.httpRoute`, which route only to the
API's Service. The chart itself carries no Tailscale. To use the Tailscale
operator with Funnel as that public path, see
[`../tailscale-operator.md`](../tailscale-operator.md).

### Repository permissions

| Permission | Access    | Why                                                                                                          |
| ---------- | --------- | ------------------------------------------------------------------------------------------------------------ |
| Contents   | Read-only | Git refs/trees/blobs for `.docz.yaml`, docs, `CHANGELOG.md`, `index.md`; also gates the push/release events. |
| Metadata   | Read-only | Mandatory for every GitHub App (repo lookup, default branch).                                                |

Nothing else — no write access of any kind. Ingestion needs no account
permissions; the one exception is **Email addresses: Read-only** if you reuse
this app for site login (see below).

### Webhook events

Subscribe to:

- **Push** — a push to the repo's default branch that touches `.docz.yaml`,
  anything under `docs_dir/`, or the repo's configured changelog file (when the
  `changelog:` block is enabled) triggers a full re-ingest (debounced; content-hash
  gated, so unchanged docs are no-ops). Pushes to other branches or unrelated
  paths are ignored.
- **Release** — received and logged only today; reserved for the future versions
  feature.
- **Repository** — when a registered repository is made private or public, it is
  ingested again, so who may read it is judged at once. A repository that was
  public, is private now, and does not name a scope under `access:` is hidden
  from every reader (`REPOS_ON_PRIVATE=keep` goes on serving it). Without this
  event the same happens at its next ingest, or when an admin checks for missed
  repositories. Other actions are ignored.

**Installation** and **Installation repositories** events are delivered to every
GitHub App automatically (no checkbox): installing the app or adding repos to an
installation onboards and enqueues an ingest per repo; uninstalling or removing
a repo hides it from every reader and deletes nothing, and its next ingest
shows it again. A repo without a `.docz.yaml` at HEAD is skipped and logged —
add the manifest and push to onboard it. A private repo's `.docz.yaml` must also
name a scope under `access:`, or its ingest is refused.

### Keys and identifiers

After creating the app:

1. Note the **App ID** (the app's About page) → `GITHUB_APP_ID`.
2. **Generate a private key** (PEM) → save as `secrets/github-app.pem`;
   `GITHUB_APP_PRIVATE_KEY` takes the file path (the compose stack mounts it as
   a Docker secret at `/run/secrets/github_app_key`) or the PEM body itself.
3. Set `GITHUB_WEBHOOK_SECRET` to the webhook secret from above.
4. **Install the app** on the account and select the docz repos — installation
   is the onboarding; there is no separate registration step. The manual
   fallback for a missed installation event is
   `docz-api -onboard owner/name@<installationID>`.

For GitHub Enterprise, point `GITHUB_API_BASE` at your instance's API root;
everything else is unchanged.

### Site login: reuse the GitHub App, or a separate OAuth app

Site login (`AUTH_PROVIDERS=github`) needs OAuth client credentials in
`GITHUB_OAUTH_CLIENT_ID` / `GITHUB_OAUTH_CLIENT_SECRET`. Two ways to get them:

**Reuse the GitHub App above** — every GitHub App supports the same OAuth web
flow, so one app can serve both ingestion and login. **Recommended for local
development** (one app to create and configure) and perfectly fine for a homelab
deployment. Three settings on the existing app:

1. Set the **Callback URL** (a separate field from the webhook URL) to
   `<AUTH_REDIRECT_BASE>/auth/callback`. Leave "Request user authorization
   during installation" unchecked — users just visit `/auth/login`.
2. **Generate a client secret** → `GITHUB_OAUTH_CLIENT_SECRET`; the app's
   **Client ID** (`Iv1.…`) → `GITHUB_OAUTH_CLIENT_ID`. The private key stays
   ingest-only.
3. Add the **account permission "Email addresses: Read-only"**. GitHub Apps
   ignore OAuth scopes (permissions replace them), and without this the email
   lookup 403s and login fails for any user whose profile email is private.
   Existing installations must re-approve the permission change.

Notes: user-token expiry is irrelevant (the service discards the GitHub token
right after the exchange — its own Redis session governs login lifetime), and
authorizing the app to log in is separate from installing it, so login access is
not limited to accounts that installed the app.

**Or a separate OAuth app** (_Settings → Developer settings → OAuth Apps_) with
the authorization callback URL `<AUTH_REDIRECT_BASE>/auth/callback` — the
cautious default for a production deployment, keeping the ingest and login
credentials in separate blast radii. The service requests the `read:user` and
`user:email` scopes; no scopes are configured on the app itself.

### Enabling Okta (OIDC)

Okta is a first-class login provider alongside GitHub. In Okta, create the app
as **Applications → Create App Integration → OIDC - OpenID Connect → Web
Application**, grant type _Authorization Code_. It must be that type: the
service holds a client secret and exchanges the code server-side, so it is a
**confidential client**. A Single-Page Application or Native app is a public
client with no secret and cannot complete the exchange.

Then add `okta` to `AUTH_PROVIDERS` and set the three `OKTA_*` variables:

```sh
AUTH_PROVIDERS=github,okta            # or just okta
OKTA_ISSUER=https://acme.okta.com/oauth2/default
OKTA_CLIENT_ID=...
OKTA_CLIENT_SECRET=...
```

The service performs OIDC discovery against `OKTA_ISSUER` **at startup** (a bad
issuer fails the boot, not the first login), then runs the standard
authorization-code flow and verifies the returned `id_token` (signature via the
issuer's JWKS, audience, issuer, expiry). Okta and Keycloak share this exact
code path — Keycloak is enabled the same way with `KEYCLOAK_*` variables. Three
Okta-specific things to get right:

1. **Match the issuer form exactly.** Okta exposes two: the org authorization
   server (`https://acme.okta.com`) and a custom/default one
   (`https://acme.okta.com/oauth2/default`). `OKTA_ISSUER` must be the value
   Okta's own discovery document reports for that app — a mismatch fails
   `id_token` verification with an issuer error. When in doubt, open
   `<issuer>/.well-known/openid-configuration` and copy the `issuer` field
   verbatim.
2. **Groups need a claim mapping.** The service requests the `groups` scope and
   reads a `groups` claim, but Okta does **not** emit one by default — add a
   groups claim to the authorization server (Security → API → Authorization
   Servers → your server → Claims) if you want `Identity.Groups` populated.
   `AUTHZ_SCOPE_MAP` keys of the form `okta:group:<name>` match against
   that claim (DESIGN-0023 §7), so without the mapping a member holds
   `public:read` only.
3. **Register the redirect URI.** The Okta app's **Sign-in redirect URIs** must
   include `<AUTH_REDIRECT_BASE>/auth/callback` (same value the GitHub flow
   uses). Also confirm the user's email is **verified** in Okta — the service
   drops an email the issuer marks `email_verified:false`.

On Kubernetes the `docz` Helm chart wires the same variables from
`auth.providers`, `api.config.oktaIssuer`, `api.config.oktaClientID` and
`api.secrets.oktaClientSecret` (Secret key `okta-client-secret`); only the
enabled providers' env and Secret keys are rendered. To source the client
secret from a secret manager, set `api.secrets.create=false` and point
`api.secrets.existingSecret` at a Secret you populate however you like — see
[the chart README](../../charts/docz/README.md).

For local development you usually run **Keycloak** instead of a hosted Okta
tenant (same OIDC code path); see
[DEVELOPMENT.md](../DEVELOPMENT.md#local-monitoring-stack-just-monitor-up).

### Enabling MCP (bearer tokens and the consent page)

With `MCP_ENABLED=true` the service mounts `/mcp` (a read-only MCP server
over the same documents the REST API serves), verifies bearer tokens at the
`/api/v1` and `/mcp` gate, and, when a login provider is configured, acts
as an OAuth 2.1 authorization server for MCP clients: `/oauth/authorize`
sends a person to docz-site's consent page at `DOCZ_SITE_URL/oauth/consent`,
`/oauth/token` redeems the code for a 15-minute JWT and a rotating refresh
token, and the three `/.well-known` documents let a client find all of it
(DESIGN-0023). Tokens an identity platform mints for agents are accepted
when their issuer is in `OAUTH_TRUSTED_ISSUERS`; each is discovered at
startup like a login provider, and the `aud` must be `OAUTH_ISSUER/mcp`.

```sh
MCP_ENABLED=true
OAUTH_SIGNING_KEY=/run/secrets/oauth_signing_key   # or the PEM body
OAUTH_ISSUER=https://docz-api.example.com          # defaults to AUTH_REDIRECT_BASE
DOCZ_SITE_URL=https://docz.example.com
OAUTH_TRUSTED_ISSUERS=https://keycloak.example.com/realms/platform
AUTHZ_SCOPE_MAP=keycloak:group:platform=platform:read;github:login:octocat=platform:read
```

A repository is visible only to a principal holding one of its
`access.scopes` (`[public:read]` when the block is absent), whether the
principal arrived by cookie, by token, or anonymously under
`AUTH_PROVIDERS=none`, where every scope is held. Under `none` there is no
person to consent, so the authorization server is not mounted and only
trusted issuers' tokens reach `/mcp`.

On Kubernetes the `docz` Helm chart renders the same variables from
`api.mcp.{enabled, issuer, siteUrl, trustedIssuers, rateLimit}` and
`api.authz.{scopeMap, cacheTtl}` (nothing while `enabled` is false), with
the key from the Secret's `oauth-signing-key`, and adds the
`DoczAPITokenFailures` alert. [RUNBOOK-0004](../../docs/runbook/0004-enable-mcp-on-docz-api.md)
walks the key, trusting Keycloak and OpenBao, a scope map, a private
repository, connecting Claude Code, and the failure modes; the metrics are
in [`contrib/README.md`](../../contrib/README.md).

## Health and observability

Three separate mechanisms answer three different questions. Keeping them
distinct is deliberate — conflating them makes an outage in one dependency
either restart healthy pods or silently do nothing.

- **Liveness:** `GET /healthz` — _the process is up_. A bare 200 that checks
  nothing downstream, because failing it makes the kubelet **restart the pod**,
  and restarting docz-api cannot fix a database that is down. Never add
  dependency checks here.
- **Readiness:** `GET /readyz` — _dependencies are connected and this pod can
  accept traffic_. Checks Postgres, Redis, and Meilisearch, returning 503 with a
  per-dependency body naming the offender. Failing it removes the pod from
  Service endpoints but leaves it running. Point your orchestrator's probes at
  both; the distroless image has no shell, so there is no in-container
  healthcheck for the service.
- **Startup credential check:** at boot the service authenticates as the GitHub
  App (`GET /app`) and logs the app id, slug and name. This is deliberately in
  **neither** probe. GitHub is not a serving dependency — the read API answers
  from Postgres and Meilisearch while GitHub is unreachable — so it must not
  gate readiness. Startup fails only on a **401** (a bad app id or a key GitHub
  will not accept) or a private key that will not parse at all — between them
  the realistic bad-credential cases. Everything else, including a 403 from a
  _suspended_ App, a rate limit, or GitHub simply being unreachable, logs a
  warning and startup continues. That asymmetry is deliberate: a false
  "permanent" would crash-loop the pod and take the read API down for a problem
  that only affects ingest, whereas a missed one costs a single warning and then
  shows up in the per-job ingest error logs.
- **Metrics:** `GET /metrics` — Prometheus exposition (disable with
  `METRICS_ENABLED=false`). Scrape it on the internal network; it is not behind
  the auth gate.
- **Tracing:** set `OTEL_EXPORTER_OTLP_ENDPOINT` (host:port, OTLP/HTTP) to a
  collector to export traces; unset, tracing is a no-op.

## Notes

- The service listens on `:8080`; only that port is published. Postgres, Redis,
  and Meilisearch stay on the private network.
- **Repo index backfill (DESIGN-0003):** the
  `/api/v1/repos/{owner}/{name}/index` endpoint serves the `docs_dir/index.md`
  cached at each repo's **last ingest**. Repos onboarded before this feature
  shipped return 404 until their next default-branch push touching `docs_dir/`
  (or `.docz.yaml`) re-ingests them — or run a manual
  `docz-api -onboard owner/name@installationID` per repo. No migration or
  backfill job is required; the docz-site's metadata fallback covers the gap.
- **Changelog opt-in (IMPL-0005):** the
  `/api/v1/repos/{owner}/{name}/changelog` endpoint serves the changelog cached
  at each repo's **last ingest**, and it is opt-in per repo — the repo's
  `.docz.yaml` must enable the `changelog:` block (`file` defaults to
  `CHANGELOG.md`; a subpath such as `charts/<name>/CHANGELOG.md` is supported).
  Repos that never enable it return 404, and any changelog cached before this
  feature shipped is **cleared** on their next ingest, since the block is
  desired state rather than a sticky cache. Nothing served that data before, so
  no consumer regresses. Opting in takes effect on the next re-ingest: a
  default-branch push touching `.docz.yaml`, `docs_dir/`, or the configured
  changelog file, or a manual
  `docz-api -onboard owner/name@installationID`.
- **Pages opt-in (IMPL-0007):** the `/api/v1/repos/{owner}/{name}/pages`
  endpoints serve the non-docz markdown a repo's `.docz.yaml` `api:` block
  publishes (docz v1.2.0). **Enabling the block publishes every `.md` under
  `docs_dir`** — brief operators accordingly: `api.exclude` is the guard rail
  for drafts and internal notes (`templates/` is always excluded), and
  `api.additional_docs` opts in repo-root files such as `CONTRIBUTING.md`.
  Like the changelog, the block is desired state: disabling it deletes the
  served pages (and their search entries) on the next ingest. Repos without
  the block serve an empty list, cost zero extra GitHub requests at fetch
  time, and are byte-for-byte untouched. Opting in takes effect on the next
  re-ingest, same triggers as the changelog above.
- **Snapshot key spellings (IMPL-0008):** as of docz v1.2.2 the
  `config_snapshot` served on repo detail carries the `.docz.yaml` key
  spellings (`changelog.enabled`, `api.landing_page`) instead of Go field
  names (`Changelog`, `API`). Rows written earlier refresh **naturally** —
  each repo's snapshot rewrites on its next ingest; a default-branch push
  or a `docz-api -onboard owner/name@installationID` nudge clears any
  stragglers at fleet scale. No backfill job exists or is needed.
- **Type dirs publish no pages (IMPL-0009):** a docz type directory's own
  `README.md` (the generated index table) is no longer served under
  `/pages`; the type surface belongs to the consumer's type route. Existing
  rows retire **naturally** — each repo's next ingest deletes them and
  purges them from the search index. The same triggers apply: a
  default-branch push under `docs_dir/`, or a `docz-api -onboard
  owner/name@installationID` nudge. Until then those stale page rows keep
  serving; nothing breaks. No backfill job exists or is needed.
- The images pin major/minor tags (`postgres:17-alpine`, `redis:7.4-alpine`,
  `getmeili/meilisearch:v1.12`); Renovate PRs updates.
- For Kubernetes, translate this to a Deployment (service) plus StatefulSets or
  managed equivalents for the three dependencies, HTTP liveness/readiness probes
  against `/healthz` and `/readyz`, and secrets from a `Secret`/CSI provider.
