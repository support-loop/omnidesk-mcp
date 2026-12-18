<a id="readme-top"></a>

<!-- PROJECT SHIELDS -->
[![Contributors][contributors-shield]][contributors-url]
[![Forks][forks-shield]][forks-url]
[![Stargazers][stars-shield]][stars-url]
[![Issues][issues-shield]][issues-url]
[![Apache License][license-shield]][license-url]
[![Go][go-shield]][go-url]

<!-- PROJECT LOGO -->
<br />
<div align="center">
  <a href="https://github.com/support-loop/omnidesk-mcp">
    <img src="https://raw.githubusercontent.com/golang-samples/gopher-vector/master/gopher.png" alt="Logo" width="120" height="120">
  </a>

<h3 align="center">OmniDesk MCP</h3>

  <p align="center">
    Model Context Protocol server exposing OmniDesk knowledge base and support cases to AI assistants and agents.
    <br />
    <a href="https://github.com/support-loop/omnidesk-mcp"><strong>Explore the docs »</strong></a>
    <br />
    <br />
    <a href="https://github.com/support-loop/omnidesk-mcp/issues">Report Bug</a>
    ·
    <a href="https://github.com/support-loop/omnidesk-mcp/issues">Request Feature</a>
  </p>
</div>



<!-- TABLE OF CONTENTS -->
- [About The Project](#about-the-project)
  - [Built With](#built-with)
- [Features](#features)
- [Getting Started](#getting-started)
  - [Prerequisites](#prerequisites)
  - [Installation](#installation)
- [Usage](#usage)
  - [MCP endpoint](#mcp-endpoint)
  - [Tools](#tools)
  - [Other endpoints](#other-endpoints)
- [Configuration](#configuration)
  - [Required](#required)
- [Contributing](#contributing)
- [License](#license)
- [Contact](#contact)
- [Acknowledgments](#acknowledgments)



<!-- ABOUT THE PROJECT -->
## About The Project

OmniDesk MCP is a Go service that serves a read-only Model Context Protocol (MCP) tool graph over streamable HTTP, backed by a typed client for the [OmniDesk](https://omnidesk.ru) support-desk REST API. It lets an MCP-capable assistant or agent search the knowledge base, list support cases (tickets), and read case conversations without leaving the chat.

Requests authenticate to OmniDesk with HTTP Basic auth built from a staff email and API key. The tool graph covers knowledge-base categories, sections and articles, plus cases and their messages; every tool validates its input before issuing an API read and maps OmniDesk error responses to model-facing messages.

### Built With

* [![Go][go-shield]][go-url]
* [![Fiber][fiber-shield]][fiber-url]
* [![Fx][fx-shield]][fx-url]
* [![MCP Go SDK][mcp-shield]][mcp-url]
* [![go-restkit][restkit-shield]][restkit-url]
* [![CLI][cli-shield]][cli-url]



<!-- FEATURES -->
## Features

* MCP endpoint `POST /api/v1/mcp` — stateless, JSON-only streamable HTTP, no session state between requests.
* Knowledge-base tools: `list_kb_categories`, `list_kb_sections`, `list_kb_articles`, `get_kb_category`, `get_kb_section`, `get_kb_article`.
* Case tools: `list_cases`, `get_case`, `list_case_messages`.
* Case filters: status (`open`/`waiting`/`closed`), requester email, subject, `created_at` range, and sort order.
* Knowledge-base full-text search (minimum 3 characters) with OmniDesk match operators, optional section filter.
* Pagination on every list tool (`limit` 1–100, `page` ≥ 1; case pages up to 500).
* Two detail modes on read tools that accept `detail` (`list_cases`, `get_case`, `list_case_messages`, `list_kb_articles`, `get_kb_article`): `concise` (default) and `detailed` (adds custom fields, labels, rating, HTML content, embedded messages). Other read tools do not accept `detail`.
* Input validation before any API call; OmniDesk errors are classified (auth, not found, validation, rate limit, upstream) into model-facing messages.
* Per-tool Prometheus metrics (`mcp_tool_calls_total`, `mcp_tool_duration_seconds`) served at `/metrics`.
* Health endpoints and generated OpenAPI docs on the same HTTP server.

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- GETTING STARTED -->
## Getting Started

Follow these steps to run the service locally.

### Prerequisites

* Go 1.26.7+
  ```sh
  go version
  ```
* `golangci-lint` v2.14.0 or later (optional but recommended)
  ```sh
  golangci-lint version
  ```
* `swag` CLI for docs generation (optional for building, required to run `make fmt`, which invokes `go generate`)
  ```sh
  go install github.com/swaggo/swag/cmd/swag@latest
  ```

### Installation

1. Clone the repo.
   ```sh
   git clone https://github.com/support-loop/omnidesk-mcp.git
   cd omnidesk-mcp
   ```
2. Download dependencies.
   ```sh
   make deps
   ```
3. Create your local configuration.
   ```sh
   cp .env.example .env
   ```
   Set at least `OMNIDESK__DOMAIN`, `OMNIDESK__STAFF_EMAIL` and `OMNIDESK__API_KEY` (see [Configuration](#configuration)).
4. Build the binary.
   ```sh
   make build
   ```

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- USAGE -->
## Usage

Run the server (default command):

```sh
go run .
```

Or run the built binary / live reload:

```sh
./bin/omnidesk-mcp        # binary produced by make build
make air                  # live reload (requires air)
```

CLI commands:

```sh
go run . --help                     # list commands
go run . serve                      # explicit serve (default)
go run . example                    # one-shot demo
go run . --version                  # print version
```

Default server address is `127.0.0.1:3000`.

### MCP endpoint

The MCP server is mounted at `POST /api/v1/mcp`. It is stateless (no session ID between requests) and answers with a single JSON response:

```sh
curl -sS -X POST http://127.0.0.1:3000/api/v1/mcp \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'
```

Point any streamable-HTTP MCP client at that URL; clients perform the protocol handshake and expose the tools below.

### Tools

| Tool                 | Key inputs                                                                                   | Purpose                                                 |
| -------------------- | -------------------------------------------------------------------------------------------- | ------------------------------------------------------- |
| `list_kb_categories` | `limit`, `page`                                                                              | List knowledge-base categories                          |
| `list_kb_sections`   | `category_id`, `limit`, `page`                                                               | List sections of one category                           |
| `list_kb_articles`   | `search`, `section_id`, `limit`, `page`, `detail`                                            | List/search articles                                    |
| `get_kb_category`    | `category_id`                                                                                | One category with full fields                           |
| `get_kb_section`     | `section_id`                                                                                 | One section with full fields                            |
| `get_kb_article`     | `article_id`, `detail`                                                                       | One article (`detail=detailed` adds `article_content`)  |
| `list_cases`         | `status`, `user_email`, `subject`, `from_time`, `to_time`, `sort`, `limit`, `page`, `detail` | List support cases                                      |
| `get_case`           | `case_id`, `detail`                                                                          | One case (`detail=detailed` adds the first 20 messages) |
| `list_case_messages` | `case_id`, `order`, `limit`, `page`, `detail`                                                | Conversation of one case, including internal notes      |

`serve` validates `omnidesk.domain` at startup: it must be an absolute URL, or the MCP tool graph fails to build and startup aborts with `base URL must be absolute`. `omnidesk.staff_email` and `omnidesk.api_key` are not checked at startup — provide all three for authenticated reads; missing credentials fail later at request time.

### Other endpoints

* Health endpoints: `/health`, `/health/live`, `/health/ready`, `/health/startup`.
* Prometheus metrics: `/metrics`.
* OpenAPI docs: `http://127.0.0.1:3000/api/v1/docs`.

Quality checks:

```sh
make fmt
make lint
make test
make coverage
```

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- CONFIGURATION -->
## Configuration

Configuration is loaded in this order (later overrides earlier):

1. Optional YAML file
2. `.env` file in the working directory
3. Process environment variables

Nested config keys use a double underscore: `omnidesk.domain` → `OMNIDESK__DOMAIN`. Copy `.env.example` to `.env` for a documented starting point.

### Required

| Variable                | Purpose                                                                 | Default |
| ----------------------- | ----------------------------------------------------------------------- | ------- |
| `OMNIDESK__DOMAIN`      | Instance URL, absolute (trailing `/api` accepted); validated at startup | —       |
| `OMNIDESK__STAFF_EMAIL` | Staff email for Basic auth; required when a tool calls OmniDesk         | —       |
| `OMNIDESK__API_KEY`     | API key for Basic auth (secret); required when a tool calls OmniDesk    | —       |

Everything else (HTTP server, HTTP client, cache, OpenAPI) has working defaults; see [`.env.example`](.env.example) for the full reference with purposes, formats and examples.

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- CONTRIBUTING -->
## Contributing

Contributions are what make the open source community such an amazing place to learn, inspire, and create. Any contributions you make are **greatly appreciated**.

If you have a suggestion that would make this better, please fork the repo and create a pull request. You can also open an issue with the tag "enhancement".
Don't forget to give the project a star! Thanks again!

1. Fork the Project
2. Create your Feature Branch (`git checkout -b feature/AmazingFeature`)
3. Commit your Changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the Branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- LICENSE -->
## License

Distributed under the Apache 2.0 License. See `LICENSE` for more information.

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- CONTACT -->
## Contact

Maintainer: [@capcom6](https://github.com/capcom6)

Project Link: [https://github.com/support-loop/omnidesk-mcp](https://github.com/support-loop/omnidesk-mcp)

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- ACKNOWLEDGMENTS -->
## Acknowledgments

* [Best README Template](https://github.com/othneildrew/Best-README-Template)
* [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk)
* [Go Fiber](https://github.com/gofiber/fiber)
* [Uber Fx](https://github.com/uber-go/fx)
* [go-restkit](https://github.com/capcom6/go-restkit)
* [go-core-fx](https://github.com/go-core-fx)
* [Shields.io](https://shields.io)

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- MARKDOWN LINKS & IMAGES -->
[contributors-shield]: https://img.shields.io/github/contributors/support-loop/omnidesk-mcp.svg?style=for-the-badge
[contributors-url]: https://github.com/support-loop/omnidesk-mcp/graphs/contributors
[forks-shield]: https://img.shields.io/github/forks/support-loop/omnidesk-mcp.svg?style=for-the-badge
[forks-url]: https://github.com/support-loop/omnidesk-mcp/network/members
[stars-shield]: https://img.shields.io/github/stars/support-loop/omnidesk-mcp.svg?style=for-the-badge
[stars-url]: https://github.com/support-loop/omnidesk-mcp/stargazers
[issues-shield]: https://img.shields.io/github/issues/support-loop/omnidesk-mcp.svg?style=for-the-badge
[issues-url]: https://github.com/support-loop/omnidesk-mcp/issues
[license-shield]: https://img.shields.io/github/license/support-loop/omnidesk-mcp.svg?style=for-the-badge
[license-url]: https://github.com/support-loop/omnidesk-mcp/blob/master/LICENSE
[go-shield]: https://img.shields.io/badge/go-1.26%2B-00ADD8?style=for-the-badge&logo=go
[go-url]: https://go.dev/
[fiber-shield]: https://img.shields.io/badge/Fiber-v3-00b894?style=for-the-badge
[fiber-url]: https://github.com/gofiber/fiber
[fx-shield]: https://img.shields.io/badge/Uber%20Fx-DI-6f42c1?style=for-the-badge
[fx-url]: https://github.com/uber-go/fx
[mcp-shield]: https://img.shields.io/badge/MCP-Go%20SDK-26A5E4?style=for-the-badge
[mcp-url]: https://github.com/modelcontextprotocol/go-sdk
[restkit-shield]: https://img.shields.io/badge/go--restkit-00ADD8?style=for-the-badge
[restkit-url]: https://github.com/capcom6/go-restkit
[cli-shield]: https://img.shields.io/badge/urfave%2Fcli-v3-00b4d8?style=for-the-badge
[cli-url]: https://github.com/urfave/cli
