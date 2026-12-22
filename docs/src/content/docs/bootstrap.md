---
title: "CLI: bootstrapping the first Project and Token"
description: Create the initial Project and its first API Token with the versiongate CLI.
---

Every write operation in VersionGate — publishing a Release, creating an
Application — requires a Project-scoped API Token
(see [`specs/decisions/authentication.md`](https://github.com/manuelzzz/versiongate/blob/main/specs/decisions/authentication.md)).
Creating the very first Project and Token is itself a write operation, so
it can't go through the authenticated HTTP API — there is no token yet to
authorize it.

VersionGate resolves this with an operator-invoked CLI command, per
[`specs/decisions/bootstrap-mechanism.md`](https://github.com/manuelzzz/versiongate/blob/main/specs/decisions/bootstrap-mechanism.md).
This is the only way to create a Project: there is no HTTP endpoint for
it.

This assumes you already have VersionGate and its database running — see
[Installation](/versiongate/installation/).

## Install the CLI

```bash
go install github.com/manuelzzz/versiongate/cmd/versiongate@latest
```

## Point it at your database

```bash
export VERSIONGATE_DATABASE_DSN="postgres://versiongate:versiongate@localhost:5432/versiongate?sslmode=disable"
```

(Adjust the DSN to match your deployment. If you're following the
[Installation](/versiongate/installation/) guide's Docker Compose setup,
this is the value already shown there.)

## Create the Project and Token

```bash
versiongate bootstrap --name "Acme"
```

```
Project created: Acme (3f2a1c9e-...)

API Token (save this now — it will not be shown again):
vg_8f3a9c...
```

The token is only ever displayed at this moment. VersionGate stores a
hash of it, not the raw value, and has no way to show it to you again
(see [`specs/decisions/authentication.md`](https://github.com/manuelzzz/versiongate/blob/main/specs/decisions/authentication.md)'s
Token storage security). Save it in your CI/CD system's secret store now.

`--name` is required; `versiongate bootstrap` without it fails before
attempting to connect to the database.

## JSON output

For scripts, add `--json` to write one JSON object to standard output.
Use this command in place of the example above. Each invocation creates a
new Project and Token.

```bash
versiongate bootstrap --name "Acme" --json
```

```json
{"project_id":"3f2a1c9e-...","project_name":"Acme","api_token":"vg_8f3a9c..."}
```

The `api_token` field contains the full token. Send it directly to your
secret store and keep the output out of CI logs.

## What this token can do

The token is scoped to the Project it was issued for
(see [`specs/domain/project.md`](https://github.com/manuelzzz/versiongate/blob/main/specs/domain/project.md)).
Use it as a bearer credential on every authenticated request:

```
Authorization: Bearer vg_8f3a9c...
```

It authorizes creating Applications, publishing/revoking Releases, and
listing/revoking Tokens under that Project — see
[Publishing Releases](/versiongate/publishing-releases/).

## Listing and revoking Tokens

If a Token is leaked or needs to be retired, you can list a Project's
Token metadata (never the secret value itself) and revoke a Token by ID
immediately — either from the CLI or over HTTP.

### Via CLI

```bash
# List token IDs and statuses for a Project
versiongate token list --project 3f2a1c9e-...

# Immediately revoke a token by ID (add --json for scriptable output)
versiongate token revoke 7b1d4e2a-...
```

### Via HTTP

```bash
# List tokens in the current Project
curl -s http://localhost:8888/tokens \
  -H "Authorization: Bearer $VERSIONGATE_TOKEN"

# Immediately revoke a token in the current Project
curl -s -X POST "http://localhost:8888/tokens/$TOKEN_ID/revoke" \
  -H "Authorization: Bearer $VERSIONGATE_TOKEN"
```

- Revocation takes effect immediately on the next request with no grace
  period.
- Revoking one Token never affects other Tokens, even in the same Project.
- Revoking an already-revoked Token is idempotent and preserves the
  original `revoked_at` timestamp.

## Current limitations

- `versiongate bootstrap` always creates a **new** Project along with its
  Token. There is currently no separate CLI command to issue an
  additional Token for an existing Project (rotation) — if you need a
  second Token today, running `bootstrap` again creates a new Project,
  not a new Token for the same one.

## Other CLI commands

```bash
versiongate version # print the CLI/server build version
```

For `versiongate migrate` (applying, rolling back, and inspecting the
database schema), see [Managing the database schema](/versiongate/migrations/).
