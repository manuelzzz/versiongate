import SwiftUI

@main
struct VersionGateDemo: App {
    var body: some Scene {
        WindowGroup { UpdateView() }
    }
}

struct UpdateView: View {
    @State private var baseURL = "http://localhost:8888"
    @State private var identifier = "acme-ios"
    @State private var version = "1.2.0"
    @State private var status = ""
    @State private var checking = false

    var body: some View {
        Form {
            TextField("Server", text: $baseURL)
            TextField("Application identifier", text: $identifier)
            TextField("Version", text: $version)
            Button("Check for updates") {
                checking = true
                status = "Checking…"
                Task {
                    defer { checking = false }
                    do {
                        let result = try await UpdateCheck.fetch(
                            baseURL: baseURL, identifier: identifier, version: version
                        )
                        switch result.action {
                        case .proceed: status = "Continue. No update needed."
                        case .optional: status = "Optional update available."
                        case .required: status = "Update required before continuing."
                        }
                        if let latest = result.latestRelease {
                            status += " Latest release: \(latest.version)."
                        }
                    } catch is URLError {
                        status = "Server unreachable. Continue offline and retry later."
                    } catch {
                        status = error.localizedDescription
                    }
                }
            }
            .disabled(checking)
            Text(status)
        }
        .autocorrectionDisabled()
    }
}
