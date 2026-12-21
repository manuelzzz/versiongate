import 'dart:convert';
import 'package:http/http.dart' as http;

enum UpdateAction {
  continueNormal,
  optional,
  required;

  static UpdateAction fromJson(String value) {
    switch (value) {
      case 'continue':
        return UpdateAction.continueNormal;
      case 'optional':
        return UpdateAction.optional;
      case 'required':
        return UpdateAction.required;
      default:
        throw FormatException('Unknown update action: $value');
    }
  }

  String get wireValue {
    switch (this) {
      case UpdateAction.continueNormal:
        return 'continue';
      case UpdateAction.optional:
        return 'optional';
      case UpdateAction.required:
        return 'required';
    }
  }
}

class LatestRelease {
  const LatestRelease({
    required this.version,
    required this.buildNumber,
  });

  final String version;
  final int buildNumber;

  factory LatestRelease.fromJson(Map<String, dynamic> json) {
    return LatestRelease(
      version: json['version'] as String,
      buildNumber: json['build_number'] as int,
    );
  }
}

class UpdateCheckResult {
  const UpdateCheckResult({
    required this.action,
    this.latestRelease,
  });

  final UpdateAction action;
  final LatestRelease? latestRelease;

  factory UpdateCheckResult.fromJson(Map<String, dynamic> json) {
    final latest = json['latest_release'];
    return UpdateCheckResult(
      action: UpdateAction.fromJson(json['action'] as String),
      latestRelease: latest is Map<String, dynamic>
          ? LatestRelease.fromJson(latest)
          : null,
    );
  }
}

class VersionGateException implements Exception {
  const VersionGateException({
    required this.statusCode,
    required this.code,
    required this.message,
  });

  final int statusCode;
  final String code;
  final String message;

  @override
  String toString() => 'VersionGateException($statusCode, $code): $message';
}

class VersionGateClient {
  VersionGateClient({
    required this.baseUrl,
    http.Client? httpClient,
    this.timeout = const Duration(seconds: 5),
  })  : _httpClient = httpClient ?? http.Client(),
        _ownsClient = httpClient == null;

  final String baseUrl;
  final Duration timeout;
  final http.Client _httpClient;
  final bool _ownsClient;

  Future<UpdateCheckResult> checkUpdate({
    required String applicationIdentifier,
    required String version,
    int? buildNumber,
  }) async {
    final queryParameters = <String, String>{
      'application_identifier': applicationIdentifier,
      'version': version,
      if (buildNumber != null) 'build_number': buildNumber.toString(),
    };

    final uri = Uri.parse(baseUrl)
        .resolve('/update-check')
        .replace(queryParameters: queryParameters);

    final response = await _httpClient.get(uri).timeout(timeout);

    if (response.statusCode == 200) {
      final decoded = jsonDecode(response.body) as Map<String, dynamic>;
      return UpdateCheckResult.fromJson(decoded);
    }

    String code = 'http_${response.statusCode}';
    String message = response.reasonPhrase ?? 'Request failed';
    try {
      final decoded = jsonDecode(response.body);
      if (decoded is Map<String, dynamic> &&
          decoded['error'] is Map<String, dynamic>) {
        final err = decoded['error'] as Map<String, dynamic>;
        code = (err['code'] as String?) ?? code;
        message = (err['message'] as String?) ?? message;
      }
    } catch (_) {
      // Keep fallback status code and reason phrase for non-JSON responses.
    }

    throw VersionGateException(
      statusCode: response.statusCode,
      code: code,
      message: message,
    );
  }

  void close() {
    if (_ownsClient) {
      _httpClient.close();
    }
  }
}
