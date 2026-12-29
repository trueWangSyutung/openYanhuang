import 'device_profile.dart';

/// Raised when SDK input or server data violates YanHuang rules.
class YanHuangException implements Exception {
  /// Creates a typed exception.
  const YanHuangException(this.code, this.message);

  /// Stable machine-readable error code.
  final YanHuangErrorCode code;

  /// Human-readable message safe for logs after redaction.
  final String message;

  @override
  String toString() => 'YanHuangException(${code.name}): $message';
}

/// Stable SDK error categories.
enum YanHuangErrorCode {
  /// One or more configuration values are invalid.
  invalidConfiguration,

  /// The privacy policy has not been agreed.
  privacyNotAgreed,

  /// An event payload exceeds the 10 MiB per-value limit.
  eventValueTooLarge,

  /// The event batch is malformed or exceeds SDK limits.
  invalidEvent,

  /// The network transport failed.
  transport,

  /// The server returned a non-success envelope.
  api,

  /// A response could not be decoded.
  decoding,
}

/// Connection and identity options shared by all YanHuang endpoints.
class YanHuangConfiguration {
  /// Creates and validates a configuration.
  YanHuangConfiguration({
    required String baseUrl,
    required String projectId,
    required String environment,
    required String appKey,
    required String packageName,
    required DeviceProfile deviceProfile,
    String? groupCode,
    String apiBasePath = '/api/v1',
    Duration timeout = const Duration(seconds: 10),
  })  : baseUrl = _requireNonBlank(baseUrl, 'baseUrl'),
        projectId = _requireNonBlank(projectId, 'projectId'),
        environment = _requireNonBlank(environment, 'environment'),
        appKey = _requireNonBlank(appKey, 'appKey'),
        packageName = _requireNonBlank(packageName, 'packageName'),
        deviceProfile = deviceProfile,
        groupCode = (groupCode == null || groupCode.trim().isEmpty)
            ? null
            : groupCode.trim(),
        apiBasePath = _normalizeBasePath(apiBasePath),
        timeout = _requirePositive(timeout) {
    final uri = Uri.tryParse(this.baseUrl);
    final scheme = uri?.scheme ?? '';
    if (uri == null ||
        !uri.hasScheme ||
        (scheme != 'http' && scheme != 'https') ||
        (uri.query.isNotEmpty) ||
        (uri.fragment.isNotEmpty)) {
      throw const YanHuangException(
        YanHuangErrorCode.invalidConfiguration,
        'baseUrl must be an http or https URL',
      );
    }
    if (this.deviceProfile.deviceId.trim().isEmpty) {
      throw const YanHuangException(
        YanHuangErrorCode.invalidConfiguration,
        'deviceProfile.deviceId is required',
      );
    }
  }

  /// Server origin without query or fragment.
  final String baseUrl;

  /// Project UUID.
  final String projectId;

  /// Environment code.
  final String environment;

  /// Application key.
  final String appKey;

  /// iOS bundle identifier or Android package name.
  final String packageName;

  /// Fallback profile used before an authorized provider is installed.
  final DeviceProfile deviceProfile;

  /// Optional configuration group code.
  final String? groupCode;

  /// API base path, normalized without surrounding slashes.
  final String apiBasePath;

  /// Request timeout.
  final Duration timeout;

  /// Builds the project or group configuration URL.
  Uri configUrl(DeviceProfile profile, {String? groupCode}) {
    final selectedGroup = groupCode ?? this.groupCode;
    final segments = <String>[
      ...Uri.parse(baseUrl).pathSegments,
      ...apiBasePath.split('/').where((x) => x.isNotEmpty),
      'configs',
      projectId,
      environment,
      if (selectedGroup != null) selectedGroup,
    ];
    final query = <String, String>{
      'app_key': appKey,
      'package_name': packageName,
      'device_id': profile.deviceId,
      if (profile.manufacturer != null) 'device_manufacturer': profile.manufacturer!,
      if (profile.brand != null) 'device_brand': profile.brand!,
      if (profile.model != null) 'device_model': profile.model!,
      if (profile.os != null) 'device_os': profile.os!,
      if (profile.osVersion != null) 'device_os_version': profile.osVersion!,
      if (profile.romVersion != null) 'device_rom_version': profile.romVersion!,
      if (profile.appVersion != null) 'app_version': profile.appVersion!,
    };
    return Uri(
      scheme: Uri.parse(baseUrl).scheme,
      host: Uri.parse(baseUrl).host,
      port: Uri.parse(baseUrl).hasPort ? Uri.parse(baseUrl).port : null,
      pathSegments: segments.where((x) => x.isNotEmpty).toList(),
      queryParameters: query,
    );
  }

  /// Builds a device action URL such as register or heartbeat.
  Uri deviceUrl(String action) {
    return _apiUrl(<String>['device', projectId, environment, _requireNonBlank(action, 'action')]);
  }

  /// Builds an experiment metric report URL.
  Uri experimentMetricUrl(String experimentId) =>
      _apiUrl(<String>[
        'metrics',
        'experiments',
        _requireNonBlank(experimentId, 'experimentId'),
        'reports',
      ]);

  /// Builds the realtime WebSocket URL.
  Uri webSocketUrl(String token, DeviceProfile profile) {
    final origin = Uri.parse(baseUrl);
    return _apiUrl(<String>['ws', 'configs', projectId, environment]).replace(
      scheme: origin.scheme == 'https' ? 'wss' : 'ws',
      queryParameters: <String, String>{
        'token': _requireNonBlank(token, 'token'),
        'app_key': appKey,
        'package_name': packageName,
        'device_id': profile.deviceId,
      },
    );
  }

  Uri _apiUrl(List<String> segments) {
    final origin = Uri.parse(baseUrl);
    return Uri(
      scheme: origin.scheme,
      host: origin.host,
      port: origin.hasPort ? origin.port : null,
      pathSegments: <String>[
        ...origin.pathSegments,
        ...apiBasePath.split('/').where((x) => x.isNotEmpty),
        ...segments.where((x) => x.isNotEmpty),
      ],
    );
  }
}

String _requireNonBlank(String value, String field) {
  final normalized = value.trim();
  if (normalized.isEmpty) {
    throw YanHuangException(
      YanHuangErrorCode.invalidConfiguration,
      '$field is required',
    );
  }
  return normalized;
}

Duration _requirePositive(Duration value) {
  if (value <= Duration.zero) {
    throw const YanHuangException(
      YanHuangErrorCode.invalidConfiguration,
      'timeout must be greater than zero',
    );
  }
  return value;
}

String _normalizeBasePath(String value) {
  final normalized = value.trim().replaceAll(RegExp(r'^/+|/+$'), '');
  if (normalized.isEmpty) {
    throw const YanHuangException(
      YanHuangErrorCode.invalidConfiguration,
      'apiBasePath is required',
    );
  }
  return normalized;
}
