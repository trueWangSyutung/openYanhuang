import Foundation
import XCTest
@testable import YanHuangSDK

private final class MockURLProtocol: URLProtocol {
    typealias Handler = (URLRequest) throws -> (HTTPURLResponse, Data)

    private static let lock = NSLock()
    private static var storedHandler: Handler?

    static var handler: Handler? {
        get {
            lock.lock()
            defer { lock.unlock() }
            return storedHandler
        }
        set {
            lock.lock()
            defer { lock.unlock() }
            storedHandler = newValue
        }
    }

    override class func canInit(with request: URLRequest) -> Bool {
        true
    }

    override class func canonicalRequest(for request: URLRequest) -> URLRequest {
        request
    }

    override func startLoading() {
        guard let handler = MockURLProtocol.handler else {
            client?.urlProtocol(self, didFailWithError: URLError(.unsupportedURL))
            return
        }
        do {
            let (response, data) = try handler(request)
            client?.urlProtocol(self, didReceive: response, cacheStoragePolicy: .notAllowed)
            client?.urlProtocol(self, didLoad: data)
            client?.urlProtocolDidFinishLoading(self)
        } catch {
            client?.urlProtocol(self, didFailWithError: error)
        }
    }

    override func stopLoading() {}
}

final class YanHuangSDKTests: XCTestCase {
    private var capturedRequests: [URLRequest] = []

    override func tearDown() {
        MockURLProtocol.handler = nil
        capturedRequests = []
        super.tearDown()
    }

    private func makeConfiguration(
        baseURL: String = "https://config.example.com",
        groupCode: String? = nil
    ) throws -> YanHuangConfiguration {
        try YanHuangConfiguration(
            baseURL: URL(string: baseURL)!,
            projectID: "proj_123",
            environment: "production",
            appKey: "ak_demo",
            packageName: "com.example.demo",
            deviceProfile: DeviceProfile(
                deviceID: "device-1",
                manufacturer: "Apple",
                brand: "Apple",
                model: "iPhone",
                os: "iOS",
                osVersion: "17.0",
                romVersion: nil,
                appVersion: "2.0.0"
            ),
            groupCode: groupCode
        )
    }

    private func makeClient(
        configuration: YanHuangConfiguration,
        handler: @escaping MockURLProtocol.Handler
    ) -> YanHuangClient {
        MockURLProtocol.handler = { [weak self] request in
            self?.capturedRequests.append(request)
            return try handler(request)
        }
        let config = URLSessionConfiguration.ephemeral
        config.protocolClasses = [MockURLProtocol.self]
        let session = URLSession(configuration: config)
        let client = YanHuangClient(
            configuration: configuration,
            session: session,
            callbackQueue: DispatchQueue(label: "com.yanhuang.sdk.tests.callback")
        )
        client.setPrivacy(
            agree: true,
            policyVersion: "2026-12",
            provider: { [configuration] in configuration.deviceProfile }
        )
        return client
    }

    private func jsonResponse(_ status: Int, _ json: String) -> (HTTPURLResponse, Data) {
        let response = HTTPURLResponse(
            url: URL(string: "https://config.example.com")!,
            statusCode: status,
            httpVersion: nil,
            headerFields: ["Content-Type": "application/json"]
        )!
        return (response, Data(json.utf8))
    }

    func testSDKOperationsRequirePrivacyAgreement() async throws {
        let configuration = try makeConfiguration()
        let client = YanHuangClient(
            configuration: configuration,
            callbackQueue: DispatchQueue(label: "com.yanhuang.sdk.tests.callback")
        )

        do {
            _ = try await client.fetchConfig()
            XCTFail("Expected privacyNotAgreed")
        } catch let error as YanHuangError {
            guard case .privacyNotAgreed = error else {
                return XCTFail("Unexpected error: \(error)")
            }
        }

        XCTAssertFalse(client.isPrivacyAgreed)
        client.setPrivacy(agree: true, policyVersion: "2026-12", deviceProfile: configuration.deviceProfile)
        XCTAssertTrue(client.isPrivacyAgreed)
        XCTAssertEqual(client.privacyPolicyVersion, "2026-12")
        client.setPrivacy(agree: false)
        XCTAssertFalse(client.isPrivacyAgreed)
        XCTAssertNil(client.privacyPolicyVersion)
    }

    func testPrivacyDeviceProfileIsFetchedForEveryRequest() async throws {
        final class ProfileBox {
            var profile: DeviceProfile

            init(profile: DeviceProfile) {
                self.profile = profile
            }
        }

        let configuration = try makeConfiguration()
        let box = ProfileBox(profile: DeviceProfile(deviceID: "live-1", brand: "Apple", model: "iPhone", os: "iOS", osVersion: "17.0", appVersion: "1.0"))
        let client = makeClient(configuration: configuration) { _ in
            self.jsonResponse(200, #"{"code":0,"data":{"configs":{},"version":1}}"#)
        }
        client.setPrivacy(agree: true, policyVersion: "2026-12", provider: { box.profile })

        _ = try await client.fetchConfig()
        XCTAssertEqual(URLComponents(string: capturedRequests[0].url!.absoluteString)?.queryItems?.first(where: { $0.name == "device_id" })?.value, "live-1")

        box.profile = DeviceProfile(deviceID: "live-2", brand: "Apple", model: "iPad", os: "iOS", osVersion: "17.1", appVersion: "1.1")
        _ = try await client.fetchConfig()
        XCTAssertEqual(URLComponents(string: capturedRequests[1].url!.absoluteString)?.queryItems?.first(where: { $0.name == "device_id" })?.value, "live-2")
    }

    func testConfigURLIncludesPathAndQueryParameters() throws {
        let configuration = try makeConfiguration()
        let url = try configuration.configURL()
        XCTAssertEqual(url.path, "/api/v1/configs/proj_123/production")
        let components = URLComponents(url: url, resolvingAgainstBaseURL: false)!
        let items = Dictionary(uniqueKeysWithValues: (components.queryItems ?? []).map { ($0.name, $0.value ?? "") })
        XCTAssertEqual(items["app_key"], "ak_demo")
        XCTAssertEqual(items["package_name"], "com.example.demo")
        XCTAssertEqual(items["device_id"], "device-1")
        XCTAssertEqual(items["device_manufacturer"], "Apple")
        XCTAssertEqual(items["device_brand"], "Apple")
        XCTAssertEqual(items["device_model"], "iPhone")
        XCTAssertEqual(items["device_os"], "iOS")
        XCTAssertEqual(items["device_os_version"], "17.0")
        XCTAssertNil(items["device_rom_version"])
        XCTAssertEqual(items["app_version"], "2.0.0")
    }

    func testConfigURLSupportsGroupOverride() throws {
        let configuration = try makeConfiguration(groupCode: "homepage")
        XCTAssertEqual(try configuration.configURL().path, "/api/v1/configs/proj_123/production/homepage")
        XCTAssertEqual(try configuration.configURL(groupCode: "checkout").path, "/api/v1/configs/proj_123/production/checkout")
    }

    func testWebSocketURLUsesSecureSchemeForHTTPS() throws {
        let configuration = try makeConfiguration()
        let url = try configuration.webSocketURL(token: "jwt-token")
        XCTAssertEqual(url.scheme, "wss")
        XCTAssertEqual(url.path, "/api/v1/ws/configs/proj_123/production")
        XCTAssertEqual(URLComponents(url: url, resolvingAgainstBaseURL: false)?.queryItems?.first?.name, "token")
        XCTAssertEqual(URLComponents(url: url, resolvingAgainstBaseURL: false)?.queryItems?.first?.value, "jwt-token")
    }

    func testInvalidConfigurationRejectsBlankAppKey() {
        XCTAssertThrowsError(try YanHuangConfiguration(
            baseURL: URL(string: "https://config.example.com")!,
            projectID: "proj_123",
            environment: "production",
            appKey: "  ",
            packageName: "com.example.demo",
            deviceProfile: DeviceProfile(deviceID: "device-1")
        ))
    }

    func testFetchConfigSuccess() async throws {
        let configuration = try makeConfiguration()
        let client = makeClient(configuration: configuration) { _ in
            self.jsonResponse(200, """
            {
              "code": 0,
              "data": {
                "configs": {
                  "app_title": {"type": "string", "value": "YanHuang"},
                  "enable_cache": {"type": "boolean", "value": true},
                  "max_retry": {"type": "number", "value": 5},
                  "ratio": {"type": "number", "value": 0.75}
                },
                "version": 3
              }
            }
            """)
        }

        let snapshot = try await client.fetchConfig()
        XCTAssertEqual(snapshot.version, 3)
        XCTAssertEqual(snapshot.string("app_title"), "YanHuang")
        XCTAssertTrue(snapshot.bool("enable_cache"))
        XCTAssertEqual(snapshot.int("max_retry"), 5)
        XCTAssertEqual(snapshot.double("ratio"), 0.75, accuracy: 0.0001)
        XCTAssertEqual(snapshot.int("missing", default: 9), 9)
        XCTAssertNil(snapshot["missing"])

        let request = try XCTUnwrap(capturedRequests.first)
        XCTAssertEqual(request.httpMethod, "GET")
        XCTAssertEqual(request.value(forHTTPHeaderField: "Accept"), "application/json")
        XCTAssertTrue(request.value(forHTTPHeaderField: "User-Agent")?.hasPrefix("YanHuangSDK-iOS/") == true)
    }

    func testFetchGroupConfigSuccessWithExperiment() async throws {
        let configuration = try makeConfiguration(groupCode: "homepage_recommend")
        let client = makeClient(configuration: configuration) { _ in
            self.jsonResponse(200, """
            {
              "code": 0,
              "data": {
                "config_group": "homepage_recommend",
                "configs": {
                  "layout": {"type": "string", "value": "grid"}
                },
                "experiment": {"id": "exp_1", "variant_id": "variant_b"},
                "version": 2
              }
            }
            """)
        }

        let snapshot = try await client.fetchGroupConfig()
        XCTAssertEqual(snapshot.groupCode, "homepage_recommend")
        XCTAssertEqual(snapshot.string("layout"), "grid")
        XCTAssertEqual(snapshot.experiment?.id, "exp_1")
        XCTAssertEqual(snapshot.experiment?.variantID, "variant_b")
        XCTAssertEqual(capturedRequests.first?.url?.path, "/api/v1/configs/proj_123/production/homepage_recommend")
    }

    func testFetchGroupConfigRequiresGroupCode() async throws {
        let configuration = try makeConfiguration()
        let client = makeClient(configuration: configuration) { _ in
            XCTFail("No request should be made")
            return self.jsonResponse(500, "{}")
        }

        do {
            _ = try await client.fetchGroupConfig()
            XCTFail("Expected invalidConfiguration error")
        } catch let error as YanHuangError {
            guard case .invalidConfiguration = error else {
                return XCTFail("Unexpected error: \(error)")
            }
        }
    }

    func testFetchConfigIgnoresDefaultGroupCode() async throws {
        let configuration = try makeConfiguration(groupCode: "homepage_recommend")
        let client = makeClient(configuration: configuration) { _ in
            self.jsonResponse(200, """
            {"code":0,"data":{"configs":{"app_title":{"type":"string","value":"Project"}},"version":1}}
            """)
        }

        let snapshot = try await client.fetchConfig()
        XCTAssertEqual(snapshot.string("app_title"), "Project")
        XCTAssertEqual(capturedRequests.first?.url?.path, "/api/v1/configs/proj_123/production")
    }

    func testFetchConfigHTTPError() async throws {
        let configuration = try makeConfiguration()
        let client = makeClient(configuration: configuration) { _ in
            self.jsonResponse(401, #"{"error":"invalid app_key or package_name"}"#)
        }

        do {
            _ = try await client.fetchConfig()
            XCTFail("Expected HTTP error")
        } catch let error as YanHuangError {
            guard case .httpStatus(let status, let message) = error else {
                return XCTFail("Unexpected error: \(error)")
            }
            XCTAssertEqual(status, 401)
            XCTAssertEqual(message, "invalid app_key or package_name")
        }
    }

    func testFetchConfigAPIErrorWithNonZeroCode() async throws {
        let configuration = try makeConfiguration()
        let client = makeClient(configuration: configuration) { _ in
            self.jsonResponse(200, #"{"code":1001,"error":"boom"}"#)
        }

        do {
            _ = try await client.fetchConfig()
            XCTFail("Expected API error")
        } catch let error as YanHuangError {
            guard case .api(let code, let message) = error else {
                return XCTFail("Unexpected error: \(error)")
            }
            XCTAssertEqual(code, 1001)
            XCTAssertEqual(message, "boom")
        }
    }

    func testFetchConfigDecodingError() async throws {
        let configuration = try makeConfiguration()
        let client = makeClient(configuration: configuration) { _ in
            self.jsonResponse(200, "not-json")
        }

        do {
            _ = try await client.fetchConfig()
            XCTFail("Expected decoding error")
        } catch let error as YanHuangError {
            guard case .decoding = error else {
                return XCTFail("Unexpected error: \(error)")
            }
        }
    }

    func testFetchConfigTransportError() async throws {
        let configuration = try makeConfiguration()
        let client = makeClient(configuration: configuration) { _ in
            throw URLError(.notConnectedToInternet)
        }

        do {
            _ = try await client.fetchConfig()
            XCTFail("Expected transport error")
        } catch let error as YanHuangError {
            guard case .transport = error else {
                return XCTFail("Unexpected error: \(error)")
            }
        }
    }

    private func bodyData(from request: URLRequest) throws -> Data {
        if let body = request.httpBody {
            return body
        }
        guard let stream = request.httpBodyStream else {
            XCTFail("Request body is unavailable")
            throw NSError(domain: "YanHuangSDKTests", code: 1)
        }
        stream.open()
        defer { stream.close() }

        var data = Data()
        let bufferSize = 4096
        var buffer = [UInt8](repeating: 0, count: bufferSize)
        while stream.streamStatus == .open && stream.hasBytesAvailable {
            let read = stream.read(&buffer, maxLength: bufferSize)
            if read <= 0 {
                break
            }
            data.append(buffer, count: read)
        }
        return data
    }

    func testDeviceURLUsesProjectAndEnvironment() throws {
        let configuration = try makeConfiguration()
        XCTAssertEqual(
            try configuration.deviceURL(action: "register").path,
            "/api/v1/device/proj_123/production/register"
        )
    }

    func testRegisterDeviceSuccess() async throws {
        let configuration = try makeConfiguration()
        let client = makeClient(configuration: configuration) { request in
            XCTAssertEqual(request.httpMethod, "POST")
            let body = try self.bodyData(from: request)
            let json = try JSONSerialization.jsonObject(with: body) as? [String: Any]
            XCTAssertEqual(json?["app_key"] as? String, "ak_demo")
            XCTAssertEqual(json?["device_id"] as? String, "device-1")
            XCTAssertEqual(json?["consent"] as? Bool, true)
            return self.jsonResponse(200, """
            {"code":0,"data":{
              "id":"device-uuid",
              "project_id":"proj_123",
              "environment":"production",
              "device_id":"device-1",
              "app_id":"app-uuid",
              "manufacturer":"Apple",
              "brand":"Apple",
              "model":"iPhone",
              "os":"iOS",
              "os_version":"17.0",
              "rom_version":null,
              "app_version":"2.0.0",
              "status":"registered",
              "consent_granted":true,
              "first_seen_at":"2026-01-01T00:00:00Z",
              "last_seen_at":"2026-01-01T00:01:00Z",
              "event_count":3,
              "online":true
            }}
            """)
        }

        let device = try await client.registerDevice(consent: true)
        XCTAssertEqual(device.id, "device-uuid")
        XCTAssertEqual(device.deviceID, "device-1")
        XCTAssertEqual(device.status, "registered")
        XCTAssertTrue(device.consentGranted)
        XCTAssertEqual(device.eventCount, 3)
        XCTAssertTrue(device.online)
        XCTAssertEqual(capturedRequests.first?.url?.path, "/api/v1/device/proj_123/production/register")
    }

    func testReportEventsSuccessAndRequestPayload() async throws {
        let configuration = try makeConfiguration()
        let client = makeClient(configuration: configuration) { request in
            XCTAssertEqual(request.value(forHTTPHeaderField: "Content-Type"), "application/json")
            let body = try self.bodyData(from: request)
            let json = try XCTUnwrap(JSONSerialization.jsonObject(with: body) as? [String: Any])
            let events = try XCTUnwrap(json["events"] as? [[String: Any]])
            XCTAssertEqual(events.first?["event_name"] as? String, "checkout.completed")
            let properties = try XCTUnwrap(events.first?["properties"] as? [String: Any])
            XCTAssertEqual(properties["count"] as? Int, 3)
            return self.jsonResponse(200, #"{"code":0,"data":{"accepted":1,"duplicate":0}}"#)
        }

        let event = TrackEvent(
            eventID: "event-1",
            name: "checkout.completed",
            date: Date(timeIntervalSince1970: 0),
            properties: [
                "count": .number(3),
                "basket": .array([.string("apple")])
            ]
        )
        let result = try await client.reportEvents([event])
        XCTAssertEqual(result.accepted, 1)
        XCTAssertEqual(result.duplicate, 0)
    }

    func testReportEventsRejectsOversizedValue() async throws {
        let configuration = try makeConfiguration()
        let client = makeClient(configuration: configuration) { _ in
            XCTFail("No request should be made")
            return self.jsonResponse(500, "{}")
        }
        let event = TrackEvent(
            name: "large.event",
            properties: ["payload": .string(String(repeating: "x", count: 10_485_761))]
        )
        do {
            _ = try await client.reportEvents([event])
            XCTFail("Expected eventValueTooLarge")
        } catch let error as YanHuangError {
            guard case .eventValueTooLarge = error else {
                return XCTFail("Unexpected error: \(error)")
            }
        }
        XCTAssertEqual(capturedRequests.count, 0)
    }

    func testReportEventsRejectsEmptyBatch() async throws {
        let configuration = try makeConfiguration()
        let client = makeClient(configuration: configuration) { _ in
            XCTFail("No request should be made")
            return self.jsonResponse(500, "{}")
        }
        do {
            _ = try await client.reportEvents([])
            XCTFail("Expected invalidEvent")
        } catch let error as YanHuangError {
            guard case .invalidEvent = error else {
                return XCTFail("Unexpected error: \(error)")
            }
        }
    }

    func testReportExperimentMetricSuccess() async throws {
        let configuration = try makeConfiguration()
        let client = makeClient(configuration: configuration) { request in
            XCTAssertEqual(request.httpMethod, "POST")
            let body = try self.bodyData(from: request)
            let json = try JSONSerialization.jsonObject(with: body) as? [String: Any]
            XCTAssertEqual(json?["metric_name"] as? String, "conversion")
            XCTAssertEqual(json?["variant_id"] as? String, "variant-1")
            return self.jsonResponse(200, """
            {"code":0,"data":{
              "id":"row-uuid",
              "report_id":"report-1",
              "project_id":"proj_123",
              "experiment_id":"exp_1",
              "variant_id":"variant-1",
              "metric_name":"conversion",
              "value":1,
              "count":1,
              "reported_at":"2026-01-01T00:00:00Z",
              "ingested_at":"2026-01-01T00:00:01Z"
            }}
            """)
        }
        let result = try await client.reportExperimentMetric(
            experimentID: "exp_1",
            variantID: "variant-1",
            metricName: "conversion",
            value: 1,
            reportID: "report-1"
        )
        XCTAssertEqual(result.reportID, "report-1")
        XCTAssertEqual(result.metricName, "conversion")
        XCTAssertEqual(capturedRequests.first?.url?.path, "/api/v1/metrics/experiments/exp_1/reports")
    }

    func testConfigUpdatedEventDecoding() throws {
        let payload = """
        {
          "type": "config_updated",
          "project_id": "proj_123",
          "config_group": "default",
          "version": 4,
          "changed_keys": ["app_title", "enable_cache"],
          "timestamp": "2026-01-01T00:00:00Z"
        }
        """
        let event = try JSONDecoder().decode(ConfigUpdatedEvent.self, from: Data(payload.utf8))
        XCTAssertEqual(event.type, "config_updated")
        XCTAssertEqual(event.projectID, "proj_123")
        XCTAssertNil(event.environment)
        XCTAssertEqual(event.configGroup, "default")
        XCTAssertEqual(event.version, 4)
        XCTAssertEqual(event.changedKeys, ["app_title", "enable_cache"])
        XCTAssertEqual(event.timestamp, "2026-01-01T00:00:00Z")
    }

    func testConfigValueHelpers() {
        XCTAssertEqual(ConfigValue(type: "number", value: .number(5)).string(), "5")
        XCTAssertEqual(ConfigValue(type: "number", value: .number(5)).int(), 5)
        XCTAssertEqual(ConfigValue(type: "boolean", value: .bool(true)).bool(default: false), true)
        XCTAssertEqual(ConfigValue(type: "string", value: .string("abc")).string(default: "x"), "abc")
        XCTAssertEqual(ConfigValue(type: "string", value: .null).string(default: "fallback"), "fallback")
    }
}
