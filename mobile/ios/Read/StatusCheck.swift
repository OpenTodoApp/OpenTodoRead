import Foundation

/// The setup check, as the Android app's (StatusCheck.kt): `GET <origin>/api/v1/status` must answer Read's status, a
/// JSON object with its version. Anything else is named: no answer, an untrusted certificate, a server that asks for
/// the phone's own certificate, or not Read. Redirects are not followed: another origin is another server.
enum StatusCheck {
    enum Outcome: Equatable { case ok, noNetwork, untrusted, clientCertificate, notRead }

    /// A status answer: 200 and JSON with a version.
    /// A proxy that asks for the phone's certificate may refuse only after the connection, with a page (nginx's 400).
    static func classify(status: Int, body: Data?, asked: Bool = false) -> Outcome {
        if asked && refuses(status) { return .clientCertificate }
        guard status == 200, let body,
              let o = try? JSONSerialization.jsonObject(with: body) as? [String: Any], o["version"] != nil else { return .notRead }
        return .ok
    }

    static func refuses(_ status: Int) -> Bool { [400, 401, 403].contains(status) }

    /// A connection that failed: certificate problems apart from everything else. `asked`: the server asked for the
    /// phone's certificate before the connection ended, which is how one without a good answer is refused.
    static func classify(error: Error, asked: Bool = false) -> Outcome {
        switch (error as NSError).code {
        case NSURLErrorServerCertificateUntrusted, NSURLErrorServerCertificateHasBadDate,
             NSURLErrorServerCertificateHasUnknownRoot, NSURLErrorServerCertificateNotYetValid:
            return .untrusted
        case NSURLErrorClientCertificateRejected, NSURLErrorClientCertificateRequired:
            return .clientCertificate
        case NSURLErrorSecureConnectionFailed:
            return asked ? .clientCertificate : .untrusted
        case NSURLErrorNetworkConnectionLost, NSURLErrorCannotConnectToHost:
            return asked ? .clientCertificate : .noNetwork
        default:
            return .noNetwork
        }
    }

    /// One check: it follows no redirect, and answers a server that asks for the phone's certificate.
    class Visit: NSObject, URLSessionTaskDelegate {
        private let lock = NSLock()
        private var wasAsked = false
        var asked: Bool { lock.withLock { wasAsked } }

        func urlSession(_ session: URLSession, task: URLSessionTask, willPerformHTTPRedirection response: HTTPURLResponse,
                        newRequest request: URLRequest, completionHandler: @escaping (URLRequest?) -> Void) {
            completionHandler(nil)
        }

        func urlSession(_ session: URLSession, task: URLSessionTask, didReceive challenge: URLAuthenticationChallenge,
                        completionHandler: @escaping (URLSession.AuthChallengeDisposition, URLCredential?) -> Void) {
            guard ClientIdentity.asked(challenge) else { return completionHandler(.performDefaultHandling, nil) }
            lock.withLock { wasAsked = true }
            guard let credential = ClientIdentity.credential(for: challenge.protectionSpace) else {
                return completionHandler(.performDefaultHandling, nil)
            }
            completionHandler(.useCredential, credential)
        }
    }

    static func run(origin: String, visit: Visit = Visit()) async -> Outcome {
        guard let url = URL(string: origin + "/api/v1/status") else { return .notRead }
        let config = URLSessionConfiguration.ephemeral
        config.timeoutIntervalForRequest = 8
        config.timeoutIntervalForResource = 12
        config.httpShouldSetCookies = false
        config.httpCookieAcceptPolicy = .never
        // A session of its own: a connection left open by the check before would not ask for the certificate again.
        let session = URLSession(configuration: config, delegate: visit, delegateQueue: nil)
        defer { session.finishTasksAndInvalidate() }
        var request = URLRequest(url: url)
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        do {
            let (data, response) = try await session.data(for: request)
            return classify(status: (response as? HTTPURLResponse)?.statusCode ?? 0, body: data.prefix(64_000), asked: visit.asked)
        } catch {
            return classify(error: error, asked: visit.asked)
        }
    }
}
