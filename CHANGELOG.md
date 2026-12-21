# Changelog

All notable changes to OmniDesk MCP are documented in this file.

## [Unreleased]

### New Features

#### MCP server

- **Streamable HTTP MCP endpoint** — `POST /api/v1/mcp` serves the MCP tool graph as a stateless, JSON-only streamable HTTP endpoint:
  ```sh
  curl -sS -X POST http://127.0.0.1:3000/api/v1/mcp \
    -H 'Content-Type: application/json' \
    -H 'Accept: application/json, text/event-stream' \
    -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'
  ```
  No session state is kept between requests; point any streamable-HTTP MCP client at the URL.

#### Knowledge base tools

- **Knowledge-base read tools** — six read-only tools over the OmniDesk knowledge base: `list_kb_categories`, `list_kb_sections`, `list_kb_articles`, `get_kb_category`, `get_kb_section`, `get_kb_article`. `list_kb_articles` accepts a full-text `search` (minimum 3 characters) and a `section_id` filter; `detail=detailed` returns article content. List tools paginate with `limit` (1–100) and `page`.

#### Case tools

- **Case read tools** — three read-only tools over OmniDesk support cases: `list_cases` (filters by `status`, requester email, `subject` and `created_at` range, plus sort order), `get_case`, and `list_case_messages` (requester and staff messages including internal notes). `detail=detailed` adds custom fields, labels, rating and delivery fields; `get_case` with `detail=detailed` includes the first 20 messages.

#### Observability

- **Per-tool Prometheus metrics** — every `tools/call` is recorded at `/metrics` as `mcp_tool_calls_total` (by tool name and outcome) and `mcp_tool_duration_seconds`.

### Removed

- **Telegram bot, webhook receiver and database module** — the service now runs only the HTTP server and MCP tool graph; the template's bot handlers, the `POST /api/v1/webhook` receiver, and the MariaDB module were removed.

### Bug Fixes

- **Case and message list ordering** — list rows were ordered lexicographically when a page held 10 or more rows (`0, 1, 10, 11, 2`); numeric row keys now compare by value, so multi-page lists keep OmniDesk's order.
- **Tool-call metrics label cardinality** — calls to unknown tool names no longer create new Prometheus label series; only registered tool names are recorded.
