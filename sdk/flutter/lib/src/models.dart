import 'dart:convert';

/// A typed configuration value returned by YanHuang.
class ConfigValue {
  /// Creates a config value.
  const ConfigValue({required this.type, required this.value});

  /// Parses a config value.
  factory ConfigValue.fromJson(Map<String, dynamic> json) => ConfigValue(
        type: '${json['type'] ?? 'string'}',
        value: json['value'],
      );

  /// Value type reported by the server.
  final String type;

  /// Raw decoded value.
  final Object? value;

  /// Converts the value to a string.
  String asString({String defaultValue = ''}) => value?.toString() ?? defaultValue;

  /// Converts the value to a bool.
  bool asBool({bool defaultValue = false}) {
    final source = value;
    if (source is bool) return source;
    if (source is String) return {'1', 'true', 'yes', 'on'}.contains(source.toLowerCase());
    return defaultValue;
  }

  /// Converts the value to an int.
  int asInt({int defaultValue = 0}) => value is num ? (value as num).toInt() : int.tryParse('$value') ?? defaultValue;

  /// Converts the value to a double.
  double asDouble({double defaultValue = 0}) =>
      value is num ? (value as num).toDouble() : double.tryParse('$value') ?? defaultValue;

  /// Returns a JSON map for structured values.
  Map<String, dynamic> asMap() {
    final source = value;
    if (source is Map<String, dynamic>) return source;
    if (source is String) {
      try {
        final decoded = jsonDecode(source);
        if (decoded is Map<String, dynamic>) return decoded;
      } on FormatException {
        return const <String, dynamic>{};
      }
    }
    return const <String, dynamic>{};
  }

  /// Converts the value to JSON.
  Map<String, dynamic> toJson() => <String, dynamic>{'type': type, 'value': value};
}

/// Snapshot returned by the project-level configuration endpoint.
class ConfigSnapshot {
  /// Creates a snapshot.
  const ConfigSnapshot({required this.configs, required this.version});

  /// Parses a snapshot.
  factory ConfigSnapshot.fromJson(Map<String, dynamic> json) => ConfigSnapshot(
        version: (json['version'] as num?)?.toInt() ?? 0,
        configs: (json['configs'] as Map<String, dynamic>? ?? const <String, dynamic>{})
            .map((k, v) => MapEntry(k, ConfigValue.fromJson(Map<String, dynamic>.from(v as Map)))),
      );

  /// Configuration values keyed by name.
  final Map<String, ConfigValue> configs;

  /// Server snapshot version.
  final int version;

  /// Reads a string value.
  String getString(String key, {String defaultValue = ''}) =>
      configs[key]?.asString(defaultValue: defaultValue) ?? defaultValue;

  /// Reads a bool value.
  bool getBool(String key, {bool defaultValue = false}) =>
      configs[key]?.asBool(defaultValue: defaultValue) ?? defaultValue;

  /// Reads an integer value.
  int getInt(String key, {int defaultValue = 0}) =>
      configs[key]?.asInt(defaultValue: defaultValue) ?? defaultValue;

  /// Reads a double value.
  double getDouble(String key, {double defaultValue = 0}) =>
      configs[key]?.asDouble(defaultValue: defaultValue) ?? defaultValue;
}

/// A configuration group with experiments.
class GroupConfigSnapshot {
  /// Creates a group snapshot.
  const GroupConfigSnapshot({
    required this.configs,
    required this.experiments,
    required this.version,
  });

  /// Parses a group snapshot.
  factory GroupConfigSnapshot.fromJson(Map<String, dynamic> json) => GroupConfigSnapshot(
        version: (json['version'] as num?)?.toInt() ?? 0,
        configs: (json['configs'] as Map<String, dynamic>? ?? const <String, dynamic>{})
            .map((k, v) => MapEntry(k, ConfigValue.fromJson(Map<String, dynamic>.from(v as Map)))),
        experiments: <String, ExperimentInfo>{
          for (final entry in (json['experiments'] as Map<String, dynamic>? ?? const <String, dynamic>{}).entries)
            entry.key: ExperimentInfo.fromJson(Map<String, dynamic>.from(entry.value as Map)),
        },
      );

  /// Configuration values in this group.
  final Map<String, ConfigValue> configs;

  /// Experiment assignments keyed by experiment identifier.
  final Map<String, ExperimentInfo> experiments;

  /// Server snapshot version.
  final int version;

  /// Reads a string.
  String getString(String key, {String defaultValue = ''}) =>
      configs[key]?.asString(defaultValue: defaultValue) ?? defaultValue;

  /// Reads a bool.
  bool getBool(String key, {bool defaultValue = false}) =>
      configs[key]?.asBool(defaultValue: defaultValue) ?? defaultValue;

  /// Reads an integer.
  int getInt(String key, {int defaultValue = 0}) =>
      configs[key]?.asInt(defaultValue: defaultValue) ?? defaultValue;

  /// Reads a double.
  double getDouble(String key, {double defaultValue = 0}) =>
      configs[key]?.asDouble(defaultValue: defaultValue) ?? defaultValue;
}

/// Experiment assignment returned to the client.
class ExperimentInfo {
  /// Creates an experiment assignment.
  const ExperimentInfo({required this.experimentId, required this.variantId});

  /// Parses an experiment assignment.
  factory ExperimentInfo.fromJson(Map<String, dynamic> json) => ExperimentInfo(
        experimentId: '${json['experiment_id'] ?? json['id'] ?? ''}',
        variantId: '${json['variant_id'] ?? json['variantId'] ?? ''}',
      );

  /// Experiment identifier.
  final String experimentId;

  /// Assigned variant identifier.
  final String variantId;
}

/// Device register or heartbeat response.
class DeviceResponse {
  /// Creates a response.
  const DeviceResponse({
    required this.deviceId,
    required this.status,
    this.online = false,
    this.lastSeenAt,
  });

  /// Parses a response.
  factory DeviceResponse.fromJson(Map<String, dynamic> json) => DeviceResponse(
        deviceId: '${json['device_id'] ?? ''}',
        status: '${json['status'] ?? ''}',
        online: json['online'] == true,
        lastSeenAt: json['last_seen_at'] == null ? null : DateTime.tryParse('${json['last_seen_at']}'),
      );

  /// Device identifier.
  final String deviceId;

  /// Device status.
  final String status;

  /// Whether the server considers the device online.
  final bool online;

  /// Last heartbeat time.
  final DateTime? lastSeenAt;
}

/// Result for a batched telemetry upload.
class EventReportResult {
  /// Creates a result.
  const EventReportResult({required this.accepted, required this.rejected});

  /// Parses a result.
  factory EventReportResult.fromJson(Map<String, dynamic> json) => EventReportResult(
        accepted: (json['accepted'] as num?)?.toInt() ?? 0,
        rejected: (json['rejected'] as num?)?.toInt() ?? 0,
      );

  /// Accepted event count.
  final int accepted;

  /// Rejected event count.
  final int rejected;
}

/// Result for an experiment metric report.
class ExperimentMetricResult {
  /// Creates a result.
  const ExperimentMetricResult({required this.accepted, required this.duplicate});

  /// Parses a result.
  factory ExperimentMetricResult.fromJson(Map<String, dynamic> json) => ExperimentMetricResult(
        accepted: json['accepted'] == true || (json['accepted'] as num?) == 1,
        duplicate: json['duplicate'] == true,
      );

  /// Whether the server accepted the report.
  final bool accepted;

  /// Whether this was an idempotent duplicate.
  final bool duplicate;
}

/// Privacy-gated KV event.
class TrackEvent {
  /// Creates an event.
  TrackEvent({
    required this.name,
    Map<String, Object?> properties = const <String, Object?>{},
    DateTime? timestamp,
    String? reportId,
  })  : properties = Map<String, Object?>.unmodifiable(properties),
        timestamp = timestamp ?? DateTime.now().toUtc(),
        reportId = reportId ?? _uuidLike();

  /// Parses an event.
  factory TrackEvent.fromJson(Map<String, dynamic> json) => TrackEvent(
        name: '${json['event_name'] ?? json['name'] ?? ''}',
        reportId: json['event_id'] == null ? null : '${json['event_id']}',
        timestamp: DateTime.tryParse('${json['event_time'] ?? ''}') ?? DateTime.now().toUtc(),
        properties: Map<String, Object?>.from(json['properties'] as Map? ?? const <String, Object?>{}),
      );

  /// Event name.
  final String name;

  /// Key-value properties.
  final Map<String, Object?> properties;

  /// Event timestamp.
  final DateTime timestamp;

  /// Idempotency identifier.
  final String reportId;

  /// Converts to the batch upload JSON shape.
  Map<String, dynamic> toJson() => <String, dynamic>{
        'event_id': reportId,
        'event_name': name,
        'event_time': timestamp.toIso8601String(),
        'properties': properties,
      };
}

/// Experiment metric upload input.
class ExperimentMetricInput {
  /// Creates metric input.
  const ExperimentMetricInput({
    required this.experimentId,
    required this.variantId,
    required this.metricName,
    required this.value,
    this.deviceId,
    this.reportId,
    this.metadata = const <String, Object?>{},
  });

  /// Experiment identifier.
  final String experimentId;

  /// Variant identifier.
  final String variantId;

  /// Metric key.
  final String metricName;

  /// Numeric metric value.
  final num value;

  /// Optional device identifier.
  final String? deviceId;

  /// Optional idempotency key.
  final String? reportId;

  /// Additional metadata.
  final Map<String, Object?> metadata;
}

/// Configuration update event from WebSocket.
class ConfigUpdateEvent {
  /// Creates an event.
  const ConfigUpdateEvent({required this.projectId, required this.environment, required this.payload});

  /// Parses an event.
  factory ConfigUpdateEvent.fromJson(Map<String, dynamic> json) => ConfigUpdateEvent(
        projectId: '${json['project_id'] ?? ''}',
        environment: '${json['environment'] ?? ''}',
        payload: Map<String, dynamic>.unmodifiable(json),
      );

  /// Project identifier.
  final String projectId;

  /// Environment code.
  final String environment;

  /// Raw server payload.
  final Map<String, dynamic> payload;
}

String _uuidLike() {
  final now = DateTime.now().microsecondsSinceEpoch;
  final random = List<int>.generate(16, (i) => (now >> (i % 8) + i * 13) & 0xff);
  return base64Url.encode(random).replaceAll('=', '');
}
