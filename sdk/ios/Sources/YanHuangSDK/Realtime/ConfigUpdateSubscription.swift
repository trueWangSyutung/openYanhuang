import Foundation

final class WebSocketCallbackState {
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
    private let state = WebSocketCallbackState()
    private let decoder: JSONDecoder = {
        let decoder = JSONDecoder()
        decoder.dateDecodingStrategy = .iso8601
        return decoder
    }()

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
