import Foundation
#if canImport(UIKit)
import UIKit
#endif

public enum JSONValue: Codable, Equatable {
    case string(String)
    case number(Double)
    case bool(Bool)
    case object([String: JSONValue])
    case array([JSONValue])
    case null

    public init(from decoder: Decoder) throws {
        let container = try decoder.singleValueContainer()
        if container.decodeNil() {
            self = .null
        } else if let value = try? container.decode(Bool.self) {
            self = .bool(value)
        } else if let value = try? container.decode(Double.self) {
            self = .number(value)
        } else if let value = try? container.decode(String.self) {
            self = .string(value)
        } else if let value = try? container.decode([String: JSONValue].self) {
            self = .object(value)
        } else if let value = try? container.decode([JSONValue].self) {
            self = .array(value)
        } else {
            throw DecodingError.dataCorruptedError(in: container, debugDescription: "Unsupported JSON value")
        }
    }

    public func encode(to encoder: Encoder) throws {
        var container = encoder.singleValueContainer()
        switch self {
        case .string(let value):
            try container.encode(value)
        case .number(let value):
            try container.encode(value)
        case .bool(let value):
            try container.encode(value)
        case .object(let value):
            try container.encode(value)
        case .array(let value):
            try container.encode(value)
        case .null:
            try container.encodeNil()
        }
    }

    public var stringValue: String? {
        if case .string(let value) = self { return value }
        return nil
    }

    public var boolValue: Bool? {
        if case .bool(let value) = self { return value }
        return nil
    }

    public var doubleValue: Double? {
        if case .number(let value) = self { return value }
        return nil
    }

    public var intValue: Int? {
        guard case .number(let value) = self, value.isFinite else { return nil }
        return Int(value)
    }
}

public struct ConfigValue: Codable, Equatable {
    public let type: String
    public let value: JSONValue

    public init(type: String, value: JSONValue) {
        self.type = type
        self.value = value
    }

    public func string(default defaultValue: String = "") -> String {
        switch value {
        case .string(let value): return value
        case .number(let value):
            if value.isFinite, value.rounded() == value, abs(value) <= Double(Int.max) {
                return String(Int(value))
            }
            return String(value)
        case .bool(let value): return String(value)
        default: return defaultValue
        }
    }

    public func bool(default defaultValue: Bool = false) -> Bool {
        guard case .bool(let value) = value else { return defaultValue }
        return value
    }

    public func int(default defaultValue: Int = 0) -> Int {
        guard case .number(let value) = value, value.isFinite else { return defaultValue }
        return Int(value)
    }

    public func double(default defaultValue: Double = 0) -> Double {
        guard case .number(let value) = value else { return defaultValue }
        return value
    }
}

public struct ConfigSnapshot: Codable, Equatable {
    public let configs: [String: ConfigValue]
    public let version: Int

    public init(configs: [String: ConfigValue], version: Int) {
        self.configs = configs
        self.version = version
    }

    public subscript(key: String) -> ConfigValue? {
        configs[key]
    }

    public func string(_ key: String, default defaultValue: String = "") -> String {
        configs[key]?.string(default: defaultValue) ?? defaultValue
    }

    public func bool(_ key: String, default defaultValue: Bool = false) -> Bool {
        configs[key]?.bool(default: defaultValue) ?? defaultValue
    }

    public func int(_ key: String, default defaultValue: Int = 0) -> Int {
        configs[key]?.int(default: defaultValue) ?? defaultValue
    }

    public func double(_ key: String, default defaultValue: Double = 0) -> Double {
        configs[key]?.double(default: defaultValue) ?? defaultValue
    }
}

public struct ExperimentInfo: Codable, Equatable {
    public let id: String
    public let variantID: String

    enum CodingKeys: String, CodingKey {
        case id
        case variantID = "variant_id"
    }

    public init(id: String, variantID: String) {
        self.id = id
        self.variantID = variantID
    }
}

public struct GroupConfigSnapshot: Codable, Equatable {
    public let groupCode: String
    public let configs: [String: ConfigValue]
    public let experiment: ExperimentInfo?
    public let version: Int

    enum CodingKeys: String, CodingKey {
        case groupCode = "config_group"
        case configs
        case experiment
        case version
    }

    public init(
        groupCode: String,
        configs: [String: ConfigValue],
        experiment: ExperimentInfo? = nil,
        version: Int
    ) {
        self.groupCode = groupCode
        self.configs = configs
        self.experiment = experiment
        self.version = version
    }

    public subscript(key: String) -> ConfigValue? {
        configs[key]
    }

    public func string(_ key: String, default defaultValue: String = "") -> String {
        configs[key]?.string(default: defaultValue) ?? defaultValue
    }

    public func bool(_ key: String, default defaultValue: Bool = false) -> Bool {
        configs[key]?.bool(default: defaultValue) ?? defaultValue
    }

    public func int(_ key: String, default defaultValue: Int = 0) -> Int {
        configs[key]?.int(default: defaultValue) ?? defaultValue
    }

    public func double(_ key: String, default defaultValue: Double = 0) -> Double {
        configs[key]?.double(default: defaultValue) ?? defaultValue
    }
}

public struct ConfigUpdatedEvent: Codable, Equatable {
    public let type: String
    public let projectID: String
    public let environment: String?
    public let configGroup: String
    public let version: Int
    public let changedKeys: [String]?
    public let timestamp: String?

    enum CodingKeys: String, CodingKey {
        case type
        case projectID = "project_id"
        case environment
        case configGroup = "config_group"
        case version
        case changedKeys = "changed_keys"
        case timestamp
    }

    public init(
        type: String = "config_updated",
        projectID: String,
        environment: String? = nil,
        configGroup: String,
        version: Int,
        changedKeys: [String]? = nil,
        timestamp: String? = nil
    ) {
        self.type = type
        self.projectID = projectID
        self.environment = environment
        self.configGroup = configGroup
        self.version = version
        self.changedKeys = changedKeys
        self.timestamp = timestamp
    }
}

