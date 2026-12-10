# Wave-1 spike verdict - MCP Streamable HTTP on Fiber

Task: T1 (retry + gate fixes). Date: 2026-12-09.

## Shipped profile

- **bridge-confirmed (primary)** - `POST /api/v1/mcp` on the existing Fiber serve command.
- **No fallback adopted** - no side `net/http` listener; `internal/commands/serve/serve.go` unchanged.
- Bridge: `internal/server/handlers/mcp` (`handler.Handler`) -> Fiber v3 `middleware/adaptor.HTTPHandler`
  -> go-sdk `mcp.NewStreamableHTTPHandler` with `StreamableHTTPOptions{Stateless:true, JSONResponse:true}`.
- One registration line added in `internal/server/module.go`; `tools/list` stays empty (no MVP tools in wave 1).

## Per-check results

| Check | Result | Evidence |
| --- | --- | --- |
| initialize + tools/list + ping | pass | Real curl to `127.0.0.1:3000/api/v1/mcp`: all `200 application/json`; `serverInfo` = `omnidesk-mcp/0.1.0`; `tools=[]`; ping result `{}`. Plain JSON, no SSE framing. |
| GET -> 405 | pass | `GET /api/v1/mcp` -> `405 Method Not Allowed`, `Allow: POST` (stateless profile). |
| JSON-RPC body pass-through | pass | `validation.Middleware` only calls `c.Next()` (fiberfx v1.0.0 `middleware.go:9-25`); echo spy through the adaptor returned the byte-identical JSON-RPC body; route stayed in the `/api/v1` group, no relocation. |
| localhost DNS-rebinding / Host | pass (fact recorded) | SDK 403 on native net/http evil Host, 200 via fasthttpadaptor because LocalAddrContextKey is absent - record this fact verbatim. `DisableLocalhostProtection` left `false` (no reason to disable; loopback bind and no client credentials bound exposure). |
| two-client concurrency | pass | Two clients each completed initialize + tools/list independently in both net/http and Fiber `app.Test` tests; no session interference. |
| >=2s delayed response | pass | 2.1s delay returned a complete JSON body in net/http and in Fiber `app.Test` with `TestConfig{Timeout:5s}`. `app.Test` default timeout is 1s; production Fiber config sets only `ErrorHandler` + `Metrics` (no 1s route timeout). |

## C4 read-only recheck

- Sources: official docs `omnidesk.ru/api/kb` and `omnidesk.ru/api/cases`, plus GET-only probes (HTTP 200).
- Article `389935` -> section `82021`; the section response carries `category_id` (provenance `25026`).
  The `kb_article` response has **no** standalone `language_id`.
- Docs for `POST /api/kb_article.json` list **no** standalone `language_id` create parameter; multilingual
  content is expressed as per-language maps keyed by language ID for title/content/tags.
- `note_staff_id` is documented only as an optional numeric "ID of staff on whose behalf the note is added".
  The omission default is **UNDOCUMENTED** and **unverified-by-readonly** (a write would be required to prove
  attribution to the authenticated staff). Keep omitting it when `OMNIDESK_STAFF_ID` is absent; do not claim the
  default as verified.
- **No mutating HTTP was performed: LIVE-WRITE-NOT-RUN.** No KB create/update and no note POST were sent.

## Live read-only GET transcript (redacted)

Probe: `GET /api/kb_category.json?limit=1` against the configured OmniDesk account (curl-equivalent form;
every auth, email, domain and header value below is redacted).

```text
$ curl -sS -i -u '[REDACTED_STAFF_EMAIL]:[REDACTED_API_KEY]' \
    'https://[REDACTED_DOMAIN]/api/kb_category.json?limit=1'
> Authorization: Basic [REDACTED]
> Accept: application/json

< HTTP/1.1 200 OK
< Content-Type: application/json
```

Envelope shape only (all values redacted):

```json
{
  "0": {
    "kb_category": { "<entity fields>": "<redacted>" }
  },
  "total_count": "<redacted number>"
}
```

Observed shape: top-level keys `0` and `total_count`; item key is the entity name `kb_category`
(not a generic item key). No credential, email, or domain values are recorded in this file.

## F1 adjudication (Wave 1 integration gate)

- **Owner decision 2026-12-09: OPTION B - accept the DNS-rebinding risk; NO Host allow-check is added to the bridge.**
- Rationale: the MCP endpoint binds `127.0.0.1:3000` by default and is unauthenticated; exposing it beyond
  loopback is an explicit owner decision already recorded in the plan. The SDK's localhost DNS-rebinding guard
  is inert through `fasthttpadaptor` because `http.LocalAddrContextKey` is absent (native net/http returns 403
  for Host `evil.example`, bridged returns 200), and this is recorded as a known fact.
- Scope: documentation-only resolution; no code change; recorded BEFORE Wave 2 tools carry server-side OmniDesk
  credentials.
- Follow-up: config/DTO/error cleanup tracked on the Tasks board as `PVTI_lAHOAZP-yM4An1nuzhPvZtM`
  (Backlog, P1, M).
- No secret values anywhere in the file.

## Wave 2 gate F1: live unknown-id behavior

Task: T10 follow-up (finding F1, medium). Documentation-only record: no code changes.

- **FACT (live-verified 2026-12-09):** OmniDesk single-item view endpoints (`kb_category/[id]`,
  `kb_section/[id]`) return HTTP `400 {"error":"incorrect_id"}` for unknown ids, NOT 404.
  Docs implied 404.
- **CURRENT BEHAVIOR:** the T2 taxonomy maps 404 -> `not_found` (httptest-covered per T10
  acceptance); a live unknown-id instead surfaces as `ErrValidation` with an isError message
  carrying the API's own text (`validation failed: status 400`). No body-based
  `incorrect_id` -> `not_found` remap was implemented - it would silently rewrite API semantics.
- **OPEN OWNER DECISION (recorded, not blocking):** optionally remap live `incorrect_id` to
  `not_found` for agent ergonomics. Default: no remap; API truth preserved in error text.
- **Gate F2:** `bin/` handling will be verified by the orchestrator (do not touch `bin/`).
- No code changes. No secret values.
