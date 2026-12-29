import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:yanhuang_sdk/yanhuang_sdk.dart';

void main() {
  YanHuangConfiguration configuration() => YanHuangConfiguration(
        baseUrl: 'https://config.example.com',
        projectId: '11111111-1111-4111-8111-111111111111',
        environment: 'dev',
        appKey: 'test-app-key',
        packageName: 'com.example.demo',
        deviceProfile: const DeviceProfile(
          deviceId: 'device-1',
          manufacturer: 'Google',
          model: 'Pixel',
          os: 'android',
          osVersion: '15',
          romVersion: 'AP2A.240805.005',
          appVersion: '1.0.0',
        ),
      );

  test('blocks all requests until privacy consent', () async {
    var requestCount = 0;
    final client = YanHuangClient(
      configuration(),
      httpClient: MockClient((request) async {
        requestCount++;
        return http.Response('{"code":0,"data":{}}', 200);
      }),
    );

    expect(client.isPrivacyAgreed, isFalse);
    expect(client.fetchConfig(), throwsA(isA<YanHuangException>()));
    await Future<void>.delayed(Duration.zero);
    expect(requestCount, 0);
    client.close();
  });

  test('config request includes device dimensions', () async {
    Uri? captured;
    final client = YanHuangClient(
      configuration(),
      httpClient: MockClient((request) async {
        captured = request.url;
        return http.Response(jsonEncode({
          'code': 0,
          'data': {'version': 2, 'configs': {'theme': {'type': 'string', 'value': 'dark'}}},
        }), 200);
      }),
    );
    client.setPrivacy(agreed: true, policyVersion: 'v1');

    final snapshot = await client.fetchConfig();
    expect(snapshot.getString('theme'), 'dark');
    expect(captured?.queryParameters['device_manufacturer'], 'Google');
    expect(captured?.queryParameters['device_rom_version'], 'AP2A.240805.005');
    client.close();
  });

  test('rejects an oversized event value before upload', () async {
    final client = YanHuangClient(
      configuration(),
      httpClient: MockClient((request) async => http.Response('{"code":0,"data":{"accepted":1,"rejected":0}}', 200)),
    );
    client.setPrivacy(agreed: true, policyVersion: 'v1');
    final event = TrackEvent(
      name: 'large_payload',
      properties: {'payload': 'x' * (10 * 1024 * 1024 + 1)},
    );

    expect(
      () => client.reportEvents([event]),
      throwsA(isA<YanHuangException>()
          .having((e) => e.code, 'code', YanHuangErrorCode.eventValueTooLarge)),
    );
    client.close();
  });
}
