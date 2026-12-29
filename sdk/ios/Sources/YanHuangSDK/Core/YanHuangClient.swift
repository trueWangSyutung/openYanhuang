import Foundation

private struct APIEnvelope<T: Decodable>: Decodable {
    let code: Int?
    let error: String?
    let data: T?
}

public final class YanHuangClient {
    public let configuration: YanHuangConfiguration
    private let session: URLSession
    private let callbackQueue: DispatchQueue
    private let decoder: JSONDecoder
    private let eventJSONEncoder: JSONEncoder
    private let privacy = SDKPrivacyState()
    private static let eventDateFormatter: ISO8601DateFormatter = {
        let formatter = ISO8601DateFormatter()
        formatter.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        return formatter
    }()

    public init(
        configuration: YanHuangConfiguration,
        session: URLSession = .shared,
        callbackQueue: DispatchQueue = .main
    ) {
        self.configuration = configuration
        self.session = session
        self.callbackQueue = callbackQueue

        let decoder = JSONDecoder()
        decoder.dateDecodingStrategy = .iso8601
        self.decoder = decoder

        let encoder = JSONEncoder()
        encoder.dateEncodingStrategy = .iso8601
        self.eventJSONEncoder = encoder
    }

    public typealias DeviceProfileProvider = () throws -> DeviceProfile

    public func setPrivacy(
        agree: Bool,
        policyVersion: String? = nil,
        deviceProfile: DeviceProfile? = nil,
        provider: DeviceProfileProvider? = nil
    ) {
        if agree {
            privacy.agree(policyVersion: policyVersion, profile: deviceProfile, provider: provider)
        } else {
            privacy.reject()
        }
    }

    public var isPrivacyAgreed: Bool {
        privacy.isAgreed
    }

    public var privacyPolicyVersion: String? {
        privacy.currentPolicyVersion
    }

    public func effectiveDeviceProfile() throws -> DeviceProfile {
        guard privacy.isAgreed else { throw YanHuangError.privacyNotAgreed }
        return try privacy.resolveProfile(fallback: configuration.deviceProfile)
    }

    public func fetchConfig(
        completion: @escaping (Result<ConfigSnapshot, Error>) -> Void
    ) {
        do {
            let profile = try effectiveDeviceProfile()
            let url = try configuration.projectConfigURL(deviceProfile: profile)
            performRequest(ConfigSnapshot.self, url: url, completion: completion)
        } catch {
            callbackQueue.async { completion(.failure(error)) }
        }
    }

    public func fetchConfig() async throws -> ConfigSnapshot {
        try await withCheckedThrowingContinuation { continuation in
            fetchConfig { result in
                continuation.resume(with: result)
            }
        }
    }

    public func fetchGroupConfig(
        groupCode: String? = nil,
        completion: @escaping (Result<GroupConfigSnapshot, Error>) -> Void
    ) {
        guard let selectedGroup = groupCode ?? configuration.groupCode, !selectedGroup.isEmpty else {
            callbackQueue.async {
                completion(.failure(YanHuangError.invalidConfiguration("groupCode is required")))
            }
            return
        }
        do {
            let profile = try effectiveDeviceProfile()
            let url = try configuration.configURL(deviceProfile: profile, groupCode: selectedGroup)
            performRequest(GroupConfigSnapshot.self, url: url, completion: completion)
        } catch {
            callbackQueue.async { completion(.failure(error)) }
        }
    }

    public func fetchGroupConfig(groupCode: String? = nil) async throws -> GroupConfigSnapshot {
        try await withCheckedThrowingContinuation { continuation in
            fetchGroupConfig(groupCode: groupCode) { result in
                continuation.resume(with: result)
            }
        }
    }

    public func registerDevice(
        consent: Bool,
        completion: @escaping (Result<Device, Error>) -> Void
    ) {
        do {
            let profile = try effectiveDeviceProfile()
            let url = try configuration.deviceURL(action: "register")
            let request = DeviceRegisterRequest(
                appKey: configuration.appKey,
                packageName: configuration.packageName,
                deviceID: profile.deviceID,
                manufacturer: profile.manufacturer,
                brand: profile.brand,
                model: profile.model,
                os: profile.os,
                osVersion: profile.osVersion,
                romVersion: profile.romVersion,
                appVersion: profile.appVersion,
                consent: consent
            )
            performPost(Device.self, url: url, body: request, completion: completion)
        } catch {
            callbackQueue.async { completion(.failure(error)) }
        }
    }

    public func registerDevice(consent: Bool) async throws -> Device {
        try await withCheckedThrowingContinuation { continuation in
            registerDevice(consent: consent) { continuation.resume(with: $0) }
        }
    }

    public func heartbeat(
        completion: @escaping (Result<Device, Error>) -> Void
    ) {
        do {
            let profile = try effectiveDeviceProfile()
            let url = try configuration.deviceURL(action: "heartbeat")
            let request = DeviceHeartbeatRequest(
                appKey: configuration.appKey,
                packageName: configuration.packageName,
                deviceID: profile.deviceID
            )
            performPost(Device.self, url: url, body: request, completion: completion)
        } catch {
            callbackQueue.async { completion(.failure(error)) }
        }
    }

    public func heartbeat() async throws -> Device {
        try await withCheckedThrowingContinuation { continuation in
            heartbeat { continuation.resume(with: $0) }
        }
    }

    public func reportEvents(
        _ events: [TrackEvent],
        completion: @escaping (Result<EventReportResult, Error>) -> Void
    ) {
        do {
            let profile = try effectiveDeviceProfile()
            let request = try makeEventReportRequest(events, deviceProfile: profile)
            let url = try configuration.deviceURL(action: "events")
            performPost(EventReportResult.self, url: url, body: request, completion: completion)
        } catch {
            callbackQueue.async { completion(.failure(error)) }
        }
    }

    public func reportEvents(_ events: [TrackEvent]) async throws -> EventReportResult {
        try await withCheckedThrowingContinuation { continuation in
            reportEvents(events) { continuation.resume(with: $0) }
        }
    }

    public func reportExperimentMetric(
        experimentID: String,
        variantID: String,
        metricName: String,
        value: Double,
        count: Int = 1,
        deviceID: String? = nil,
        reportID: String? = nil,
        timestamp: Date? = nil,
        metadata: [String: JSONValue]? = nil,
        completion: @escaping (Result<ExperimentMetricResult, Error>) -> Void
    ) {
        do {
            let profile = try effectiveDeviceProfile()
            guard !experimentID.isEmpty, !variantID.isEmpty else {
                throw YanHuangError.invalidEvent("experimentID and variantID are required")
            }
            guard metricName.count <= 64 else {
                throw YanHuangError.invalidEvent("metric_name must be no longer than 64 characters")
            }
            guard count > 0 else {
                throw YanHuangError.invalidEvent("count must be greater than zero")
            }
            let request = ExperimentMetricRequest(
                projectID: configuration.projectID,
                appKey: configuration.appKey,
                packageName: configuration.packageName,
                deviceID: deviceID ?? profile.deviceID,
                variantID: variantID,
                metricName: metricName,
                value: value,
                count: count,
                reportID: reportID,
                reportedAt: timestamp.map(Self.eventDateFormatter.string(from:)),
                metadata: metadata
            )
            let url = try configuration.experimentMetricURL(experimentID: experimentID)
            performPost(ExperimentMetricResult.self, url: url, body: request, completion: completion)
        } catch {
            callbackQueue.async { completion(.failure(error)) }
        }
    }

    public func reportExperimentMetric(
        experimentID: String,
        variantID: String,
        metricName: String,
        value: Double,
        count: Int = 1,
        deviceID: String? = nil,
        reportID: String? = nil,
        timestamp: Date? = nil,
        metadata: [String: JSONValue]? = nil
    ) async throws -> ExperimentMetricResult {
        try await withCheckedThrowingContinuation { continuation in
            reportExperimentMetric(
                experimentID: experimentID,
                variantID: variantID,
                metricName: metricName,
                value: value,
                count: count,
                deviceID: deviceID,
                reportID: reportID,
                timestamp: timestamp,
                metadata: metadata
            ) { continuation.resume(with: $0) }
        }
    }

    public func observeConfigUpdates(
        token: String,
        onEvent: @escaping (ConfigUpdatedEvent) -> Void,
        onError: ((Error) -> Void)? = nil,
        onClosed: ((Int?, String?) -> Void)? = nil
    ) throws -> ConfigUpdateSubscription {
        let profile = try effectiveDeviceProfile()
        let url = try configuration.webSocketURL(token: token, deviceProfile: profile)
        let task = session.webSocketTask(with: url)
        let subscription = ConfigUpdateSubscription(
            task: task,
            callbackQueue: callbackQueue,
            onEvent: onEvent,
            onError: onError,
            onClosed: onClosed
        )
        subscription.start()
        return subscription
    }

    private func performRequest<T: Decodable>(
        _ type: T.Type,
        url: URL,
        method: String = "GET",
        body: Data? = nil,
        completion: @escaping (Result<T, Error>) -> Void
    ) {
        var request = URLRequest(
            url: url,
            cachePolicy: .reloadIgnoringLocalCacheData,
            timeoutInterval: configuration.timeout
        )
        request.httpMethod = method
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        request.setValue("YanHuangSDK-iOS/0.1.0", forHTTPHeaderField: "User-Agent")
        if let body {
            request.setValue("application/json", forHTTPHeaderField: "Content-Type")
            request.httpBody = body
        }

        session.dataTask(with: request) { [weak self] data, response, error in
            guard let self else { return }
            let result: Result<T, Error> = self.parseResponse(data: data, response: response, error: error)
            self.callbackQueue.async {
                completion(result)
            }
        }.resume()
    }

    private func performPost<T: Decodable, B: Encodable>(
        _ type: T.Type,
        url: URL,
        body: B,
        completion: @escaping (Result<T, Error>) -> Void
    ) {
        do {
            let data = try eventJSONEncoder.encode(body)
            performRequest(type, url: url, method: "POST", body: data, completion: completion)
        } catch {
            callbackQueue.async { completion(.failure(error)) }
        }
    }

    private func makeEventReportRequest(_ events: [TrackEvent], deviceProfile: DeviceProfile) throws -> EventReportRequest {
        guard !events.isEmpty else {
            throw YanHuangError.invalidEvent("events must not be empty")
        }
        guard events.count <= 100 else {
            throw YanHuangError.invalidEvent("events must contain no more than 100 items")
        }
        var payloads = [TrackEventPayload]()
        payloads.reserveCapacity(events.count)
        for (index, event) in events.enumerated() {
            guard isValidEventName(event.name) else {
                throw YanHuangError.invalidEvent("invalid event_name at index \(index)")
            }
            guard event.properties.count <= 100 else {
                throw YanHuangError.invalidEvent("properties must contain no more than 100 keys at index \(index)")
            }
            for (key, value) in event.properties {
                guard !key.isEmpty, key.count <= 128 else {
                    throw YanHuangError.invalidEvent("property key length must be between 1 and 128 at index \(index)")
                }
                let encoded = try eventJSONEncoder.encode(value)
                guard encoded.count <= 10 * 1024 * 1024 else {
                    throw YanHuangError.eventValueTooLarge("property value for \(key) exceeds 10485760 bytes")
                }
            }
            payloads.append(TrackEventPayload(
                eventID: event.eventID,
                eventName: event.name,
                eventTime: event.date.map(Self.eventDateFormatter.string(from:)),
                properties: event.properties
            ))
        }
        return EventReportRequest(
            appKey: configuration.appKey,
            packageName: configuration.packageName,
            deviceID: deviceProfile.deviceID,
            appVersion: deviceProfile.appVersion,
            manufacturer: deviceProfile.manufacturer,
            romVersion: deviceProfile.romVersion,
            events: payloads
        )
    }

    private func isValidEventName(_ name: String) -> Bool {
        guard name.count <= 64, let first = name.unicodeScalars.first else { return false }
        guard CharacterSet.alphanumerics.contains(first) else { return false }
        let allowed = CharacterSet.alphanumerics.union(CharacterSet(charactersIn: "_.:-"))
        return name.unicodeScalars.allSatisfy { allowed.contains($0) }
    }

    private func parseResponse<T: Decodable>(
        data: Data?,
        response: URLResponse?,
        error: Error?
    ) -> Result<T, Error> {
        if let error {
            return .failure(YanHuangError.transport(error.localizedDescription))
        }
        guard let httpResponse = response as? HTTPURLResponse else {
            return .failure(YanHuangError.invalidResponse)
        }

        let body = data ?? Data()
        let envelope: APIEnvelope<T>?
        do {
            envelope = try decoder.decode(APIEnvelope<T>.self, from: body)
        } catch {
            envelope = nil
        }

        if !(200..<300).contains(httpResponse.statusCode) {
            let message = envelope?.error ?? String(data: body, encoding: .utf8)
            return .failure(YanHuangError.httpStatus(httpResponse.statusCode, message))
        }
        guard let envelope else {
            let decodeError = (try? decoder.decode(APIEnvelope<T>.self, from: body))
                .map { _ in "unknown error" } ?? "invalid JSON body"
            if body.isEmpty {
                return .failure(YanHuangError.decoding("empty response body"))
            }
            return .failure(YanHuangError.decoding(decodeError))
        }
        if let message = envelope.error, !message.isEmpty {
            return .failure(YanHuangError.api(code: envelope.code, message: message))
        }
        if let code = envelope.code, code != 0 {
            return .failure(YanHuangError.api(code: code, message: envelope.error ?? "request failed"))
        }
        guard let payload = envelope.data else {
            return .failure(YanHuangError.decoding("missing data field"))
        }
        return .success(payload)
    }
}
