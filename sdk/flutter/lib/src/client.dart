import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:http/http.dart' as http;
import 'package:web_socket_channel/web_socket_channel.dart';
import 'package:web_socket_channel/status.dart' as ws_status;

import 'configuration.dart';
import 'device_profile.dart';
import 'models.dart';

/// Provides a fresh device profile after privacy consent.
typedef DeviceProfileProvider = FutureOr<DeviceProfile> Function();

/// Callback used by [YanHuangClient.observeConfigUpdates].
typedef ConfigUpdateListener = void Function(ConfigUpdateEvent event);

/// Flutter YanHuang SDK entry point.
class YanHuangClient {
  /// Creates a client.
  YanHuangClient(this.configuration, {http.Client? httpClient})
      : _http = httpClient ?? http.Client();

  /// Shared connection settings.
  final YanHuangConfiguration configuration;
  final http.Client _http;

  bool _privacyAgreed = false;
  String? _policyVersion;
  DeviceProfile? _profile;
  DeviceProfileProvider? _provider;
  bool _closed = false;

  /// Whether privacy consent is currently granted.
  bool get isPrivacyAgreed => _privacyAgreed;

  /// Current privacy-policy version, when supplied.
  String? get privacyPolicyVersion => _policyVersion;

  /// Records consent or revokes all SDK data access.
  void setPrivacy({
    required bool agreed,
    String? policyVersion,
    DeviceProfile? deviceProfile,
    DeviceProfileProvider? provider,
  }) {
    if (!agreed) {
      _privacyAgreed = false;
      _policyVersion = null;
      _profile = null;
      _provider = null;
      return;
    }
    _privacyAgreed = true;
    _policyVersion = policyVersion;
    _profile = deviceProfile;
    _provider = provider;
  }

  /// Resolves the profile authorized by the current consent state.
  Future<DeviceProfile> effectiveDeviceProfile() async {
    if (!_privacyAgreed) {
      throw const YanHuangException(
        YanHuangErrorCode.privacyNotAgreed,
        'User privacy consent is required before SDK data access',
      );
    }
    final provider = _provider;
    final profile = provider == null ? _profile ?? configuration.deviceProfile : await provider();
    if (profile.deviceId.trim().isEmpty) {
      throw const YanHuangException(
        YanHuangErrorCode.invalidConfiguration,
        'deviceProfile.deviceId is required',
      );
    }
    _profile = profile;
    return profile;
  }

  /// Fetches project configuration.
  Future<ConfigSnapshot> fetchConfig() async {
    final profile = await effectiveDeviceProfile();
    final json = await _getJson(configuration.configUrl(profile));
    return ConfigSnapshot.fromJson(json);
  }

  /// Fetches one configuration group.
  Future<GroupConfigSnapshot> fetchGroupConfig({String? groupCode}) async {
    final profile = await effectiveDeviceProfile();
    final json = await _getJson(configuration.configUrl(profile, groupCode: groupCode));
    return GroupConfigSnapshot.fromJson(json);
  }

  /// Registers the device.
  Future<DeviceResponse> registerDevice({bool consent = false}) async {
    final profile = await effectiveDeviceProfile();
    final json = await _postJson(
      configuration.deviceUrl('register'),
      <String, dynamic>{
        ...profile.toJson(),
        'app_key': configuration.appKey,
        'package_name': configuration.packageName,
        'consent': consent,
      },
    );
    return DeviceResponse.fromJson(json);
  }

  /// Sends a heartbeat.
  Future<DeviceResponse> heartbeat() async {
    final profile = await effectiveDeviceProfile();
    final json = await _postJson(configuration.deviceUrl('heartbeat'), profile.toJson());
    return DeviceResponse.fromJson(json);
  }

  /// Reports a batch of KV events.
  Future<EventReportResult> reportEvents(List<TrackEvent> events) async {
    if (events.isEmpty || events.length > 100) {
      throw const YanHuangException(
        YanHuangErrorCode.invalidEvent,
        'events must contain between 1 and 100 items',
      );
    }
    final profile = await effectiveDeviceProfile();
    for (final event in events) {
      _validateEvent(event);
    }
    final json = await _postJson(
      configuration.deviceUrl('events'),
      <String, dynamic>{
        'device': profile.toJson(),
        'events': events.map((e) => e.toJson()).toList(),
      },
    );
    return EventReportResult.fromJson(json);
  }

  /// Reports one experiment metric.
  Future<ExperimentMetricResult> reportExperimentMetric(ExperimentMetricInput input) async {
    final profile = await effectiveDeviceProfile();
    final json = await _postJson(
      configuration.experimentMetricUrl(input.experimentId),
      <String, dynamic>{
        'variant_id': input.variantId,
        'metric_name': input.metricName,
        'value': input.value,
        'device_id': input.deviceId ?? profile.deviceId,
        'report_id': input.reportId,
        'reported_at': DateTime.now().toUtc().toIso8601String(),
        'metadata': input.metadata,
      },
    );
    return ExperimentMetricResult.fromJson(json);
  }

  /// Subscribes to realtime configuration updates.
  ConfigUpdateSubscription observeConfigUpdates({
    required String token,
    required ConfigUpdateListener onEvent,
    void Function(Object error)? onError,
    void Function()? onDone,
  }) {
    return ConfigUpdateSubscription._(
      configuration,
      token,
      onEvent,
      onError,
      onDone,
    );
  }

  /// Releases the HTTP client. Do not reuse the client after closing.
  void close() {
    if (_closed) return;
    _closed = true;
    _http.close();
  }

  void _validateEvent(TrackEvent event) {
    if (!RegExp(r'^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$').hasMatch(event.name)) {
      throw YanHuangException(YanHuangErrorCode.invalidEvent, 'invalid event name: ${event.name}');
    }
    if (event.properties.length > 100) {
      throw const YanHuangException(
        YanHuangErrorCode.invalidEvent,
        'an event may contain at most 100 properties',
      );
    }
    for (final value in event.properties.values) {
      final encoded = utf8.encode(jsonEncode(value));
      if (encoded.length > 10 * 1024 * 1024) {
        throw const YanHuangException(
          YanHuangErrorCode.eventValueTooLarge,
          'each event property value must be no larger than 10 MiB',
        );
      }
    }
  }

  Future<Map<String, dynamic>> _getJson(Uri url) async {
    return _decode(await _send(_http.get(url).timeout(configuration.timeout)));
  }

  Future<Map<String, dynamic>> _postJson(Uri url, Map<String, dynamic> body) async {
    return _decode(await _send(http.post(
      url,
      headers: _headers(),
      body: jsonEncode(body),
    ).timeout(configuration.timeout)));
  }

  Future<http.Response> _send(Future<http.Response> request) async {
    if (_closed) {
      throw const YanHuangException(
        YanHuangErrorCode.transport,
        'YanHuangClient has been closed',
      );
    }
    try {
      return await request;
    } on TimeoutException {
      throw const YanHuangException(YanHuangErrorCode.transport, 'request timed out');
    } on http.ClientException catch (error) {
      throw YanHuangException(YanHuangErrorCode.transport, error.message);
    }
  }

  Map<String, String> _headers() => <String, String>{
        'Accept': 'application/json',
        'Content-Type': 'application/json;charset=utf-8',
        'User-Agent': 'YanHuangSDK-Flutter/0.3.0',
      };

  Map<String, dynamic> _decode(http.Response response) {
    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw YanHuangException(
        YanHuangErrorCode.api,
        'HTTP ${response.statusCode}: ${_safeBody(response.body)}',
      );
    }
    Object? decoded;
    try {
      decoded = response.bodyBytes.isEmpty ? null : jsonDecode(utf8.decode(response.bodyBytes));
    } on FormatException {
      throw const YanHuangException(YanHuangErrorCode.decoding, 'server response is not valid JSON');
    }
    if (decoded is! Map<String, dynamic>) {
      throw const YanHuangException(YanHuangErrorCode.decoding, 'server envelope must be an object');
    }
    final code = decoded['code'];
    if (code is int && code != 0) {
      throw YanHuangException(YanHuangErrorCode.api, '${decoded['error'] ?? 'server returned code $code'}');
    }
    final data = decoded['data'];
    if (data == null) return <String, dynamic>{};
    if (data is! Map<String, dynamic>) {
      throw const YanHuangException(YanHuangErrorCode.decoding, 'server data must be an object');
    }
    return data;
  }

  String _safeBody(String body) => body.length > 512 ? '${body.substring(0, 512)}...' : body;
}

/// Active realtime configuration subscription.
class ConfigUpdateSubscription {
  ConfigUpdateSubscription._(
    YanHuangConfiguration configuration,
    String token,
    ConfigUpdateListener onEvent,
    void Function(Object)? onError,
    void Function()? onDone,
  ) {
    _channel = WebSocketChannel.connect(configuration.webSocketUrl(token, configuration.deviceProfile));
    _subscription = _channel!.stream.listen(
      (Object? message) {
        try {
          final decoded = jsonDecode('$message');
          if (decoded is Map<String, dynamic>) {
            onEvent(ConfigUpdateEvent.fromJson(decoded));
          }
        } on FormatException catch (error) {
          onError?.call(error);
        }
      },
      onError: onError,
      onDone: onDone,
      cancelOnError: true,
    );
  }

  late final WebSocketChannel _channel;
  late final StreamSubscription<Object?> _subscription;

  /// Stops listening and closes the WebSocket.
  Future<void> cancel() async {
    await _subscription.cancel();
    await _channel.ready;
    await _channel.sink.close(ws_status.normalClosure);
  }
}
