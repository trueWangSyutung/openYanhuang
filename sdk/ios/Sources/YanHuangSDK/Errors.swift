import Foundation

public enum YanHuangError: Error, LocalizedError {
    case invalidConfiguration(String)
    case invalidURL
    case invalidResponse
    case httpStatus(Int, String?)
    case api(code: Int?, message: String)
    case decoding(String)
    case transport(String)

    public var errorDescription: String? {
        switch self {
        case .invalidConfiguration(let message):
            return message
        case .invalidURL:
            return "Unable to build YanHuang request URL"
        case .invalidResponse:
            return "Invalid response from YanHuang server"
        case .httpStatus(let status, let message):
            if let message, !message.isEmpty {
                return "YanHuang HTTP \(status): \(message)"
            }
            return "YanHuang HTTP \(status)"
        case .api(let code, let message):
            if let code {
                return "YanHuang API error \(code): \(message)"
            }
            return "YanHuang API error: \(message)"
        case .decoding(let message):
            return "Failed to decode YanHuang response: \(message)"
        case .transport(let message):
            return "YanHuang transport error: \(message)"
        }
    }
}
