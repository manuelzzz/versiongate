---
title: Integrating update-check in a mobile client
description: Use the unauthenticated update-check endpoint from a mobile client.
---

`/update-check` is how a mobile client asks VersionGate whether it should
continue normally, notify the user of an available update, or require an
update before continuing. It's the read counterpart to
[Publishing Releases](/versiongate/publishing-releases/). See also the
interactive [OpenAPI Reference](/versiongate/api-reference/),
[Swagger UI](/versiongate/swagger/), or raw
[`openapi.yaml`](/versiongate/openapi.yaml).

## No authentication required

This endpoint takes **no** `Authorization` header and needs none — see
[`specs/decisions/authentication.md`](https://github.com/manuelzzz/versiongate/blob/main/specs/decisions/authentication.md).
The Application identifier it takes is not a secret: it's safe to embed
directly in your mobile app's source or build configuration. The data
returned (whether an update is available, and for what version) is
information your own app's users are already entitled to see by running
the app.

## Request

```
GET /update-check?application_identifier=acme-ios&version=1.2.0&build_number=180
```

| Parameter | Required | Meaning |
|---|---|---|
| `application_identifier` | yes | The Application's public identifier, set when it was created (see [Publishing Releases](/versiongate/publishing-releases/)). |
| `version` | yes | The client's current version, `MAJOR.MINOR.PATCH`. |
| `build_number` | no | The client's current build number. Accepted for descriptive symmetry with publishing, but it never affects the outcome — only `version` does. If present, it's still validated (a malformed value is a bad request, not silently ignored). |

## Response

```json
{
  "action": "required",
  "latest_release": {
    "version": "1.4.0",
    "build_number": 214
  }
}
```

- `action` is one of `continue`, `optional`, or `required`.
- `latest_release` is the highest-versioned non-revoked Release known for
  the Application — present whenever the Application has at least one
  Release, regardless of `action`. It's omitted only when the Application
  has no Releases at all.

Client handling:

- `continue` — nothing to do. This also covers a client already ahead of
  every registered Release (e.g. a beta build) — that's expected, not an
  error.
- `optional` — a newer Release exists; you may prompt the user, but
  should not block them.
- `required` — the client must update before continuing. `latest_release`
  is always safe to direct the user to, even if a different, older
  Release was the one that actually established the requirement.

Nothing else is returned: no binary, no download URL, no store metadata —
VersionGate doesn't distribute binaries, only release metadata.

## Error responses

```json
{ "error": { "code": "validation_error", "message": "..." } }
```

| Cause | `code` | HTTP status |
|---|---|---|
| Missing `application_identifier`, malformed `version`, or malformed `build_number` | `validation_error` | 400 |
| Unknown Application, or an Application/Project that has been deactivated | `not_found` | 404 |
| Unexpected server-side failure | `internal_error` | 500 |

A deactivated Application (or one whose Project is deactivated) is
reported identically to an Application that doesn't exist at all — never
as `continue`, and never distinguishable from a genuinely unknown
identifier.

A client version that fails to parse as `MAJOR.MINOR.PATCH` is rejected
outright (`validation_error`) — it is never coerced or defaulted to any
outcome.

## Mobile integration examples

Example apps for Flutter, React Native (TypeScript) and [native iOS (Swift)](https://github.com/manuelzzz/versiongate/tree/main/examples/swift) are
available under
[`examples/`](https://github.com/manuelzzz/versiongate/tree/main/examples).

### Flutter (Dart)

See the complete project in
[`examples/flutter/`](https://github.com/manuelzzz/versiongate/tree/main/examples/flutter):

```dart
import 'dart:convert';
import 'package:http/http.dart' as http;

Future<void> checkForUpdate({
  required String baseUrl,
  required String applicationIdentifier,
  required String version,
}) async {
  final uri = Uri.parse(baseUrl).resolve('/update-check').replace(
    queryParameters: {
      'application_identifier': applicationIdentifier,
      'version': version,
    },
  );

  final response = await http.get(uri).timeout(const Duration(seconds: 5));
  if (response.statusCode != 200) {
    // Handle validation_error (400), not_found (404), or fail-open.
    return;
  }

  final data = jsonDecode(response.body) as Map<String, dynamic>;
  final latestVersion = data['latest_release']?['version'] as String?;

  switch (data['action']) {
    case 'continue':
      break; // Proceed normally.
    case 'optional':
      // Show a dismissible prompt mentioning latestVersion.
      break;
    case 'required':
      // Show a blocking screen/dialog directing the user to latestVersion.
      break;
  }
}
```

### React Native (TypeScript)

See the complete Expo + TypeScript project in
[`examples/react-native/`](https://github.com/manuelzzz/versiongate/tree/main/examples/react-native):

```ts
type UpdateAction = 'continue' | 'optional' | 'required';

interface UpdateCheckResponse {
  action: UpdateAction;
  latest_release?: { version: string; build_number: number };
}

export async function checkForUpdate(
  baseUrl: string,
  applicationIdentifier: string,
  version: string,
): Promise<void> {
  const url = new URL('/update-check', baseUrl);
  url.searchParams.set('application_identifier', applicationIdentifier);
  url.searchParams.set('version', version);

  const response = await fetch(url.toString());
  if (!response.ok) {
    // Handle validation_error (400), not_found (404), or fail-open.
    return;
  }

  const data = (await response.json()) as UpdateCheckResponse;
  switch (data.action) {
    case 'continue':
      break; // Proceed normally.
    case 'optional':
      // Show a dismissible Alert mentioning data.latest_release?.version.
      break;
    case 'required':
      // Show a blocking Modal directing the user to data.latest_release?.version.
      break;
  }
}
```

### Practical client notes

- **Fail-open on network errors:** wrap the call in a short timeout (e.g. 5 seconds) and let the app continue when VersionGate is unreachable so offline users are not locked out.
- **Localhost in emulators:** use `http://localhost:8888` on the iOS Simulator and `http://10.0.2.2:8888` on the Android Emulator.
- **Public read-only sandbox:** you can also point the Flutter or React Native examples at `https://versiongate.onrender.com` with `application_identifier=demo-ios` to test all three actions (`1.3.0` → `continue`, `1.2.0` → `optional`, `1.0.0` → `required`) without running Docker locally.
