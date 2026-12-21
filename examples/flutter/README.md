# VersionGate Flutter Example

Minimal Flutter client consuming `GET /update-check` and demonstrating the three update outcomes (`continue`, `optional`, `required`).

## Prerequisites

- [Flutter SDK](https://docs.flutter.dev/get-started/install)
- A running VersionGate server seeded with `acme-ios` releases (see [`../README.md`](../README.md))

## Run

```bash
cd examples/flutter
flutter pub get
flutter run
```

> **Note:** On the iOS Simulator, `http://localhost:8888` reaches your host machine directly. On the Android Emulator, change **Base URL** in the app to `http://10.0.2.2:8888`.
