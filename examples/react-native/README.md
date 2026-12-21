# VersionGate React Native (TypeScript) Example

Minimal Expo + TypeScript client consuming `GET /update-check` and demonstrating the three update outcomes (`continue`, `optional`, `required`).

## Prerequisites

- Node.js (v18+)
- Expo Go app on a physical device, iOS Simulator, or Android Emulator
- A running VersionGate server seeded with `acme-ios` releases (see [`../README.md`](../README.md))

## Run

```bash
cd examples/react-native
npm install
npx expo start
```

To type-check without running the bundler:

```bash
npm run typecheck
```

> **Note:** On the iOS Simulator, `http://localhost:8888` reaches your host machine directly. On the Android Emulator, change **Base URL** in the app to `http://10.0.2.2:8888`.
