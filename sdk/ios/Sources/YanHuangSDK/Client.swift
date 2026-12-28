import Foundation

private struct APIEnvelope<T: Decodable>: Decodable {
    let code: Int?
    let error: String?
    let data: T?
}

private final class CallbackState {
    private let lock = NSLock()
    private var cancelled = false

    func markCancelled() -> Bool {
        lock.lock()
        defer { lock.unlock() }
        let wasCancelled = cancelled
        cancelled = true
        return wasCancelled
    }

    var isCancelled: Bool {
        lock.lock()
        defer { lock.unlock() }
        return cancelled
    }
}

public final class ConfigUpdateSubscription {
    private let task: URLSessionWebSocketTask
    private let callbackQueue: DispatchQueue
    private let onEvent: (ConfigUpdatedEvent) -> Void
    private let onError: ((Error) -> Void)?
    private let onClosed: ((Int?, String?) -> Void)?
    private let state = CallbackState()
    private let decoder = JSONDecoder()

    init(
        task: URLSessionWebSocketTask,
        callbackQueue: DispatchQueue,
        onEvent: @escaping (ConfigUpdatedEvent) -> Void,
        onError: ((Error) -> Void)?,
        onClosed: ((Int?, String?) -> Void)?
    ) {
        self.task = task
        self.callbackQueue = callbackQueue
        self.onEvent = onEvent
        self.onError = onError
        self.onClosed = onClosed
    }

    func start() {
        task.resume()
        receiveNext()
    }

    public func cancel(closeCode: URLSessionWebSocketTask.CloseCode = .normalClosure, reason: Data? = nil) {
        guard !state.markCancelled() else { return }
        task.cancel(with: closeCode, reason: reason)
    }

    private func receiveNext() {
        task.receive { [weak self] result in
            guard let self, !self.state.isCancelled else { return }
            switch result {
            case .success(let message):
                switch message {
                case .string(let text):
                    self.handlePayload(Data(text.utf8))
                case .data(let data):
                    self.handlePayload(data)
                @unknown default:
                    break
                }
                if !self.state.isCancelled {
                    self.receiveNext()
                }
            case .failure(let error):
                if !self.state.isCancelled {
                    let wrapped = YanHuangError.transport(error.localizedDescription)
                    self.callbackQueue.async {
                        self.onError?(wrapped)
                        self.onClosed?(self.task.closeCode.rawValue, self.task.closeReason.flatMap { String(data: $0, encoding: .utf8) })
                    }
                }
            }
        }
    }

    private func handlePayload(_ data: Data) {
        do {
            let event = try decoder.decode(ConfigUpdatedEvent.self, from: data)
            callbackQueue.async { [onEvent] in
                onEvent(event)
            }
        } catch {
            let wrapped = YanHuangError.decoding(error.localizedDescription)
            callbackQueue.async { [onError] in
                onError?(wrapped)
            }
        }
    }
}

public final class YanHuangClient {
    public let configuration: YanHuangConfiguration
    private let session: URLSession
    private let callbackQueue: DispatchQueue
    private let decoder = JSONDecoder()

    public init(
        configuration: YanHuangConfiguration,
        session: URLSession = .shared,
        callbackQueue: DispatchQueue = .main
    ) {
        self.configuration = configuration
        self.session = session
        self.callbackQueue = callbackQueue
    }

    public func fetchConfig(
        completion: @escaping (Result<ConfigSnapshot, Error>) -> Void
    ) {
        do {
            let url = try configuration.projectConfigURL()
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
            let url = try configuration.configURL(groupCode: selectedGroup)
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

    public func observeConfigUpdates(
        token: String,
        onEvent: @escaping (ConfigUpdatedEvent) -> Void,
        onError: ((Error) -> Void)? = nil,
        onClosed: ((Int?, String?) -> Void)? = nil
    ) throws -> ConfigUpdateSubscription {
        let url = try configuration.webSocketURL(token: token)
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
        completion: @escaping (Result<T, Error>) -> Void
    ) {
        var request = URLRequest(
            url: url,
            cachePolicy: .reloadIgnoringLocalCacheData,
            timeoutInterval: configuration.timeout
        )
        request.httpMethod = "GET"
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        request.setValue("YanHuangSDK-iOS/0.1.0", forHTTPHeaderField: "User-Agent")

        session.dataTask(with: request) { [weak self] data, response, error in
            guard let self else { return }
            let result: Result<T, Error> = self.parseResponse(data: data, response: response, error: error)
            self.callbackQueue.async {
                completion(result)
            }
        }.resume()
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
