<p align="center">
  <img src="docs/public/favicon.svg" width="96" height="96" alt="VersionGate logo">
</p>

# VersionGate

[![CI](https://github.com/manuelzzz/versiongate/actions/workflows/ci.yml/badge.svg)](https://github.com/manuelzzz/versiongate/actions/workflows/ci.yml)
[![Docs](https://github.com/manuelzzz/versiongate/actions/workflows/docs.yml/badge.svg)](https://github.com/manuelzzz/versiongate/actions/workflows/docs.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A lightweight, self-hosted, API-first service for managing mobile
application releases and evaluating update policies. Given a client's
current version, it decides whether the app should continue normally, be
notified that an update is available, or be required to update before
continuing.

VersionGate does not distribute application binaries — it only manages
release metadata and update policies.

## Quick start

Requires Docker and Docker Compose, plus a Go toolchain for the CLI
(bootstrap/migrations):

```bash
git clone https://github.com/manuelzzz/versiongate.git
cd versiongate
docker compose up -d
```

Then apply the database schema and create your first Project and API
Token with the CLI:

```bash
go install github.com/manuelzzz/versiongate/cmd/versiongate@latest

export VERSIONGATE_DATABASE_DSN="postgres://versiongate:versiongate@localhost:5432/versiongate?sslmode=disable"
versiongate migrate up
versiongate bootstrap --name "My Project"
```

See [Installation](https://manuelzzz.github.io/versiongate/installation/)
and [CLI bootstrap](https://manuelzzz.github.io/versiongate/bootstrap/)
for the full walkthrough.

## Demo

![VersionGate end-to-end demo](docs/public/demo.gif)

Real terminal session showing `docker compose up -d`, schema migration,
project bootstrap, publishing `1.1.0` (`optional`), `1.2.0` (`required`),
and `1.3.0` (`optional`), and querying `/update-check` across all three
outcomes:

```console
$ docker compose up -d
 ✔ Container versiongate-postgres-1  Healthy
 ✔ Container versiongate-server-1    Started

$ versiongate migrate up
migrations applied

$ versiongate bootstrap --name "Demo"
Project created: Demo (4e8a612a-21e3-4363-8837-aabc72c488cb)

API Token (save this now — it will not be shown again):
vg_GhFhkDPU-g5U_WbUIGGXKJ8vOWBpTYLLnL9TSYkHcqo

# Create Application "acme-ios" and publish 1.1.0 (optional), 1.2.0 (required), 1.3.0 (optional)
$ curl -s -X POST http://localhost:8888/applications \
  -H "Authorization: Bearer $VERSIONGATE_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"identifier":"acme-ios","display_name":"Acme (iOS)","platform":"ios"}'
{"id":"6faca975-0b63-46d1-81c2-8faaac612357","project_id":"4e8a612a-21e3-4363-8837-aabc72c488cb","identifier":"acme-ios","display_name":"Acme (iOS)","platform":"ios","active":true,...}

# Check update policies for three client versions:
$ curl -s "http://localhost:8888/update-check?application_identifier=acme-ios&version=1.3.0"
{"action":"continue","latest_release":{"version":"1.3.0","build_number":130}}

$ curl -s "http://localhost:8888/update-check?application_identifier=acme-ios&version=1.2.0"
{"action":"optional","latest_release":{"version":"1.3.0","build_number":130}}

$ curl -s "http://localhost:8888/update-check?application_identifier=acme-ios&version=1.0.0"
{"action":"required","latest_release":{"version":"1.3.0","build_number":130}}
```

## Try it live

A read-only public sandbox is available at
<https://versiongate.onrender.com>, pre-seeded with `demo-ios` (`1.1.0`
`optional`, `1.2.0` `required`, `1.3.0` `optional`). Write endpoints
remain authenticated and private.

```bash
# Continue (already on latest)
curl -s "https://versiongate.onrender.com/update-check?application_identifier=demo-ios&version=1.3.0"
# {"action":"continue","latest_release":{"version":"1.3.0","build_number":130}}

# Optional update available
curl -s "https://versiongate.onrender.com/update-check?application_identifier=demo-ios&version=1.2.0"
# {"action":"optional","latest_release":{"version":"1.3.0","build_number":130}}

# Required update (1.2.0 is mandatory)
curl -s "https://versiongate.onrender.com/update-check?application_identifier=demo-ios&version=1.0.0"
# {"action":"required","latest_release":{"version":"1.3.0","build_number":130}}
```

> Hosted on a free tier (Render + Neon): the first request after idle time may take a few seconds to wake up.

## Documentation

Full docs: <https://manuelzzz.github.io/versiongate/> (source under
[`docs/`](docs/), built with Astro + Starlight per
[`specs/decisions/docs-site.md`](specs/decisions/docs-site.md)).

- [Installation](https://manuelzzz.github.io/versiongate/installation/)
  — Docker-based install, and how to uninstall.
- [Reverse proxy (TLS & rate limiting)](https://manuelzzz.github.io/versiongate/reverse-proxy/)
  — production nginx setup for TLS and `/update-check` rate limiting.
- [CLI bootstrap](https://manuelzzz.github.io/versiongate/bootstrap/) —
  creating the first Project and API Token with the CLI.
- [Managing the database schema](https://manuelzzz.github.io/versiongate/migrations/)
  — applying, rolling back, and inspecting migrations.
- [Publishing Releases](https://manuelzzz.github.io/versiongate/publishing-releases/)
  — publishing a Release from CI/CD.
- [Update Check](https://manuelzzz.github.io/versiongate/update-check/)
  — integrating the update-check endpoint in a mobile client.
- [OpenAPI Reference](https://manuelzzz.github.io/versiongate/api-reference/)
  — interactive HTTP API reference
  ([`docs/public/openapi.yaml`](docs/public/openapi.yaml)).
- [Swagger UI](https://manuelzzz.github.io/versiongate/swagger/) —
  Swagger UI documentation (also served directly at `GET /swagger` on
  any running VersionGate instance, e.g.
  <https://versiongate.onrender.com/swagger>).
- [Mobile Examples](examples/) — runnable [Flutter](examples/flutter/)
  and [React Native (TypeScript)](examples/react-native/) apps handling
  `continue`, `optional`, and `required`.
- [Contribute](https://manuelzzz.github.io/versiongate/contribute/) —
  building, testing, and contributing (see also
  [`CONTRIBUTING.md`](CONTRIBUTING.md), the canonical version).

## Project knowledge

- [`specs/`](specs/) — domain concepts, protocols, and architectural
  decisions: the source of truth for *why* VersionGate is shaped the way
  it is.
- [`.rules/`](.rules/) — development rules and coding guidelines
  governing *how* code is written in this repository.
- [`AGENTS.md`](AGENTS.md) — entry point for how repository knowledge is
  organized, for humans and AI agents alike.

## License

[MIT](LICENSE)
