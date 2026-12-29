# VersionGate Mobile Integration Examples

Self-contained mobile client examples demonstrating how to consume VersionGate's unauthenticated [`GET /update-check`](../docs/src/content/docs/update-check.md) endpoint and handle all three update actions (`continue`, `optional`, `required`):

- [Flutter (Dart)](./flutter/) — minimal Flutter app using `package:http`
- [iOS (Swift)](./swift/) — SwiftUI app using `URLSession`
- [React Native (TypeScript / Expo)](./react-native/) — minimal Expo app using `fetch`

## Local setup (shared for all examples)

Start VersionGate and PostgreSQL, apply migrations, and bootstrap an initial Project and API Token:

```bash
docker compose up -d

export VERSIONGATE_DATABASE_DSN="postgres://versiongate:versiongate@localhost:5432/versiongate?sslmode=disable"
versiongate migrate up
versiongate bootstrap --name "Demo"
```

Export the API Token printed by `versiongate bootstrap`:

```bash
export VERSIONGATE_TOKEN="<paste-token-here>"
```

Create an Application (`acme-ios`) and save its `id` from the response:

```bash
curl -s -X POST http://localhost:8888/applications \
  -H "Authorization: Bearer $VERSIONGATE_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
        "identifier": "acme-ios",
        "display_name": "Acme (iOS)",
        "platform": "ios"
      }'
```

Export the returned `id`:

```bash
export APPLICATION_ID="<paste-application-id-here>"
```

Publish three Releases so all three update-check outcomes can be tested:

```bash
# 1.1.0 (optional)
curl -s -X POST "http://localhost:8888/applications/$APPLICATION_ID/releases" \
  -H "Authorization: Bearer $VERSIONGATE_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"version": "1.1.0", "build_number": 110, "policy": "optional"}'

# 1.2.0 (required)
curl -s -X POST "http://localhost:8888/applications/$APPLICATION_ID/releases" \
  -H "Authorization: Bearer $VERSIONGATE_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"version": "1.2.0", "build_number": 120, "policy": "required"}'

# 1.3.0 (optional)
curl -s -X POST "http://localhost:8888/applications/$APPLICATION_ID/releases" \
  -H "Authorization: Bearer $VERSIONGATE_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"version": "1.3.0", "build_number": 130, "policy": "optional"}'
```

## Scenarios to test

| Client `version` | Expected `action` | `latest_release.version` | Why |
|---|---|---|---|
| `1.3.0` | `continue` | `1.3.0` | Client is already on the latest Release |
| `1.2.0` | `optional` | `1.3.0` | Only `1.3.0` (`optional`) is ahead |
| `1.0.0` | `required` | `1.3.0` | `1.2.0` (`required`) is ahead, so updating is mandatory |
