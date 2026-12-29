# VersionGate for iOS

This SwiftUI demo checks the public update endpoint with Foundation's URLSession. It displays the decision and the latest version when available. No API token belongs in the app.

1. Follow the [shared setup](../README.md) to start VersionGate on port 8888 and seed the three releases for `acme-ios`.
2. In Xcode create an iOS App using SwiftUI and Swift, targeting iOS 16 or later. Remove the generated app entry point and ContentView. Add both Swift files in this directory to the app target.
3. For local HTTP testing, set **App Transport Security Settings → Allow Local Networking** to **Yes** in the target's Info settings. Use HTTPS for a deployed server.
4. Run on an iOS Simulator. Keep `http://localhost:8888` and `acme-ios` and tap **Check for updates** with each version.

| Version | Expected result |
| --- | --- |
| 1.3.0 | Continue |
| 1.2.0 | Optional update |
| 1.0.0 | Required update |

Try `1.2` for a validation error, an unknown application identifier for a not-found response, or stop the server to see the offline message. The demo displays the decision. In a production app, gate access on a required update and link to your own store listing.
