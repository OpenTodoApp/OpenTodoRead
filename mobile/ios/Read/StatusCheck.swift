import Foundation

/// The setup check, as the Android app's (StatusCheck.kt): `GET <origin>/api/v1/status` must answer Read's status, a
/// JSON object with its version. Anything else is named: no answer, an untrusted certificate, or not Read. Redirects
/// are not followed: another origin is another server.
enum StatusCheck {
    enum Outcome: Equatable { case ok, noNetwork, untrusted, notRead }

    /// A status answer: 200 and JSON with a version.
    static func classify(status: Int, body: Data?) -> Outcome {
        guard status == 200, let body,
              let o = try? JSONSerialization.jsonObject(with: body) as? [String: Any], o["version"] != nil else { return .notRead }
        return .ok
    }

    /// A connection that failed: certificate problems apart from everything else.
    static func classify(error: Error) -> Outcome {
        let code = (error as NSError).code
        let certificate: Set<Int> = [NSURLErrorServerCertificateUntrusted, NSURLErrorServerCertificateHasBadDate,
                                     NSURLErrorServerCertificateHasUnknownRoot, NSURLErrorServerCertificateNotYetValid,
                                     NSURLErrorSecureConnectionFailed, NSURLErrorClientCertificateRejected]
        return certificate.contains(code) ? .untrusted : .noNetwork
    }

    private final class NoRedirects: NSObject, URLSessionTaskDelegate {
        func urlSession(_ session: URLSession, task: URLSessionTask, willPerformHTTPRedirection response: HTTPURLResponse,
                        newRequest request: URLRequest, completionHandler: @escaping (URLRequest?) -> Void) {
            completionHandler(nil)
        }
    }

    private static let session: URLSession = {
        let config = URLSessionConfiguration.ephemeral
        config.timeoutIntervalForRequest = 8
        config.timeoutIntervalForResource = 12
        config.httpShouldSetCookies = false
        config.httpCookieAcceptPolicy = .never
        return URLSession(configuration: config, delegate: NoRedirects(), delegateQueue: nil)
    }()

    static func run(origin: String) async -> Outcome {
        guard let url = URL(string: origin + "/api/v1/status") else { return .notRead }
        var request = URLRequest(url: url)
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        do {
            let (data, response) = try await session.data(for: request)
            return classify(status: (response as? HTTPURLResponse)?.statusCode ?? 0, body: data.prefix(64_000))
        } catch {
            return classify(error: error)
        }
    }
}
