import Foundation

struct UpdateCheck: Decodable {
    enum Action: String, Decodable {
        case proceed = "continue"
        case optional, required
    }

    struct Release: Decodable {
        let version: String
    }

    let action: Action
    let latestRelease: Release?

    private struct Failure: Decodable {
        struct Detail: Decodable {
            let code: String
            let message: String
        }
        let error: Detail
    }

    enum CheckError: LocalizedError {
        case invalidURL
        case invalidResponse
        case server(String)

        var errorDescription: String? {
            switch self {
            case .invalidURL: return "Check the server address."
            case .invalidResponse: return "Unexpected response from VersionGate."
            case .server(let message): return message
            }
        }
    }

    static func fetch(baseURL: String, identifier: String, version: String) async throws -> Self {
        guard var parts = URLComponents(string: baseURL),
              let scheme = parts.scheme, ["http", "https"].contains(scheme),
              parts.host != nil else { throw CheckError.invalidURL }
        parts.path = "/update-check"
        parts.queryItems = [
            URLQueryItem(name: "application_identifier", value: identifier),
            URLQueryItem(name: "version", value: version)
        ]
        guard let url = parts.url else { throw CheckError.invalidURL }
        let request = URLRequest(url: url, timeoutInterval: 5)
        let (data, response) = try await URLSession.shared.data(for: request)
        guard let http = response as? HTTPURLResponse else { throw CheckError.invalidResponse }
        let decoder = JSONDecoder()
        decoder.keyDecodingStrategy = .convertFromSnakeCase
        guard http.statusCode == 200 else {
            let failure = try? decoder.decode(Failure.self, from: data)
            switch failure?.error.code {
            case "validation_error": throw CheckError.server("Invalid request: " + (failure?.error.message ?? ""))
            case "not_found": throw CheckError.server("Application not found. Check the identifier.")
            default: throw CheckError.server("Server returned HTTP \(http.statusCode).")
            }
        }
        let result = try decoder.decode(Self.self, from: data)
        guard result.action == .proceed || result.latestRelease != nil else {
            throw CheckError.invalidResponse
        }
        return result
    }
}
