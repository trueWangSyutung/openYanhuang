---
name: yanhuang-sdk-integration
description: Help an application team integrate the YanHuang iOS, Android, Flutter or Kotlin Multiplatform SDK. Use for SDK installation, initialization, privacy consent, permissions, DeviceProfile, configuration fetching, experiment assignment, KV events, experiment metrics and WebSocket subscriptions.
---

# YanHuang SDK Integration

## Overview

Guide users through a compliant SDK integration and verify that all client capabilities work before release.

## Choose the SDK

| Platform | Package | Network client |
| --- | --- | --- |
| iOS | Swift Package `YanHuangSDK` | URLSession |
| Android | Java Library / AAR | OkHttp |
| Flutter | `sdk/flutter` | package:http |
| KMP | `sdk/kmp` | Ktor |

## Integration Sequence

1. Obtain `projectId`, `environment`, `appKey` and package identifier from YanHuang.
2. Create `YanHuangConfiguration`.
3. Show the user agreement and privacy policy.
4. Call `setPrivacy(true)` only after explicit consent.
5. Register the device and start heartbeat.
6. Fetch project or group configuration.
7. Track business events and report experiment metrics.
8. Subscribe to configuration updates if realtime refresh is required.

## Privacy Rules

- No SDK data request before consent.
- Do not collect IMEI, IDFA, GAID, Android ID, MAC, serial or precise location.
- Use an application-owned resettable `device_id`.
- Call `setPrivacy(false)` when consent is withdrawn.
- Production traffic uses HTTPS.

## Android Permission

```xml
<uses-permission android:name="android.permission.INTERNET" />
```

`ACCESS_NETWORK_STATE` is optional and only needed for network-type analysis.

## Minimal Flutter Example

```dart
final client = YanHuangClient(YanHuangConfiguration(
  baseUrl: 'https://your-domain/api/v1',
  projectId: projectId,
  environment: 'production',
  appKey: appKey,
  packageName: 'com.example.app',
  deviceProfile: DeviceProfile(deviceId: deviceId),
));

client.setPrivacy(agreed: true, policyVersion: '2026-12-29');
final config = await client.fetchGroupConfig(groupCode: 'app_home');
```

## Acceptance Checklist

- [ ] Consent denial prevents all SDK network calls.
- [ ] Configuration returns expected keys and experiment variants.
- [ ] Device appears in the management console.
- [ ] KV events appear in event queries.
- [ ] Experiment metrics appear in the dashboard.
- [ ] WebSocket updates refresh local state.
- [ ] Logs contain no App Secret or user identifiers.
