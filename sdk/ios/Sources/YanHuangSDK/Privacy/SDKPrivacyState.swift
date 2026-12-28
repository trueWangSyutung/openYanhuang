import Foundation

final class SDKPrivacyState {
    private let lock = NSLock()
    private var agreed = false
    private var policyVersion: String?
    private var profile: DeviceProfile?
    private var provider: (() throws -> DeviceProfile)?

    func agree(
        policyVersion: String?,
        profile: DeviceProfile?,
        provider: (() throws -> DeviceProfile)?
    ) {
        lock.lock()
        defer { lock.unlock() }
        agreed = true
        self.policyVersion = policyVersion
        self.provider = provider
        if profile != nil {
            self.profile = profile
        } else if provider == nil, self.profile == nil {
            self.profile = DeviceProfile.current()
        }
    }

    func reject() {
        lock.lock()
        defer { lock.unlock() }
        agreed = false
        policyVersion = nil
        profile = nil
        provider = nil
    }

    var isAgreed: Bool {
        lock.lock()
        defer { lock.unlock() }
        return agreed
    }

    var currentPolicyVersion: String? {
        lock.lock()
        defer { lock.unlock() }
        return policyVersion
    }

    func resolveProfile(fallback: DeviceProfile) throws -> DeviceProfile {
        lock.lock()
        let storedProfile = profile
        let storedProvider = provider
        lock.unlock()
        if let storedProvider {
            return try storedProvider()
        }
        return storedProfile ?? fallback
    }
}
