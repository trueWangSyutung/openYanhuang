/// Immutable device metadata sent with YanHuang requests.
class DeviceProfile {
  /// Creates a device profile.
  const DeviceProfile({
    required this.deviceId,
    this.manufacturer,
    this.brand,
    this.model,
    this.os,
    this.osVersion,
    this.romVersion,
    this.appVersion,
    this.networkType,
  });

  /// Parses a server or storage response.
  factory DeviceProfile.fromJson(Map<String, dynamic> json) => DeviceProfile(
        deviceId: '${json['device_id'] ?? ''}',
        manufacturer: json['manufacturer'] as String?,
        brand: json['brand'] as String?,
        model: json['model'] as String?,
        os: json['os'] as String?,
        osVersion: json['os_version'] as String?,
        romVersion: json['rom_version'] as String?,
        appVersion: json['app_version'] as String?,
        networkType: json['network_type'] as String?,
      );

  /// Stable application-owned device identifier.
  final String deviceId;

  /// Device manufacturer, such as Apple, Xiaomi or Samsung.
  final String? manufacturer;

  /// Device brand when distinct from manufacturer.
  final String? brand;

  /// Device model name.
  final String? model;

  /// Operating system name.
  final String? os;

  /// Operating system version.
  final String? osVersion;

  /// ROM or firmware version.
  final String? romVersion;

  /// Host application version.
  final String? appVersion;

  /// Best-effort network label.
  final String? networkType;

  /// Returns a copy with selected fields replaced.
  DeviceProfile copyWith({
    String? deviceId,
    String? manufacturer,
    String? brand,
    String? model,
    String? os,
    String? osVersion,
    String? romVersion,
    String? appVersion,
    String? networkType,
  }) =>
      DeviceProfile(
        deviceId: deviceId ?? this.deviceId,
        manufacturer: manufacturer ?? this.manufacturer,
        brand: brand ?? this.brand,
        model: model ?? this.model,
        os: os ?? this.os,
        osVersion: osVersion ?? this.osVersion,
        romVersion: romVersion ?? this.romVersion,
        appVersion: appVersion ?? this.appVersion,
        networkType: networkType ?? this.networkType,
      );

  /// Converts the profile to the server JSON representation.
  Map<String, dynamic> toJson() => <String, dynamic>{
        'device_id': deviceId,
        if (manufacturer != null) 'manufacturer': manufacturer,
        if (brand != null) 'brand': brand,
        if (model != null) 'model': model,
        if (os != null) 'os': os,
        if (osVersion != null) 'os_version': osVersion,
        if (romVersion != null) 'rom_version': romVersion,
        if (appVersion != null) 'app_version': appVersion,
        if (networkType != null) 'network_type': networkType,
      };
}
