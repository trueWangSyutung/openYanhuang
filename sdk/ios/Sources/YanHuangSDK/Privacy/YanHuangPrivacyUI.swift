#if canImport(UIKit) && os(iOS)
import UIKit

public extension YanHuangClient {
    func requestPrivacy(
        from presenter: UIViewController,
        title: String = "用户协议与隐私政策",
        message: String = "继续使用 YanHuang SDK 前，请同意用户协议与隐私政策。SDK 将获取设备品牌、型号、系统版本和应用版本，并用于配置下发与设备指标统计。",
        policyVersion: String = "2026-12",
        completion: @escaping (Result<DeviceProfile, Error>) -> Void
    ) {
        DispatchQueue.main.async {
            if self.isPrivacyAgreed {
                do {
                    completion(.success(try self.effectiveDeviceProfile()))
                } catch {
                    completion(.failure(error))
                }
                return
            }

            let alert = UIAlertController(title: title, message: message, preferredStyle: .alert)
            alert.addAction(UIAlertAction(title: "同意", style: .default) { _ in
                self.setPrivacy(
                    agree: true,
                    policyVersion: policyVersion,
                    provider: { DeviceProfile.current() }
                )
                completion(.success(DeviceProfile.current()))
            })
            alert.addAction(UIAlertAction(title: "不同意", style: .cancel) { _ in
                self.setPrivacy(agree: false)
                completion(.failure(YanHuangError.privacyNotAgreed))
            })
            presenter.present(alert, animated: true)
        }
    }
}
#endif
