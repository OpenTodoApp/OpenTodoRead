import Network
import SwiftUI
import WebKit
import XCTest
@testable import Read

/// The phone's certificate against a server on this device that wants one: the check's requests and the web view's.
/// The certificates in `Certificates/` were made for these tests; their password is `read`.
@MainActor
final class ClientIdentityTests: XCTestCase {
    private var server: Server!

    override func setUp() async throws {
        ClientIdentity.forget()
        server = try await Server.start(identity: ClientIdentity.read(Self.file("server"), password: "read").0)
    }

    override func tearDown() async throws {
        server.stop()
        ClientIdentity.forget()
    }

    nonisolated static func file(_ name: String) throws -> Data {
        try Data(contentsOf: XCTUnwrap(Bundle(for: ClientIdentityTests.self).url(forResource: name, withExtension: "p12")))
    }

    func testAFileOfOpenSSL3AndAnOlderOne() throws {
        for name in ["client", "client-legacy"] {
            let (identity, chain) = try ClientIdentity.read(Self.file(name), password: "read")
            XCTAssertEqual(ClientIdentity.path(of: identity, among: chain.reversed()).count, 1, "\(name): the intermediate, not the root")
        }
    }

    func testAWrongPasswordAndAnotherFile() throws {
        XCTAssertThrowsError(try ClientIdentity.read(Self.file("client-legacy"), password: "no")) {
            XCTAssertEqual($0 as? ClientIdentity.Problem, .password)
        }
        XCTAssertThrowsError(try ClientIdentity.read(Data("not a certificate".utf8), password: "")) {
            XCTAssertEqual($0 as? ClientIdentity.Problem, .unreadable)
        }
    }

    func testOnlyForItsServerAndForgotten() throws {
        try ClientIdentity.keep(Self.file("client-legacy"), password: "read", for: "https://read.example.com")
        func space(_ host: String, _ port: Int) -> URLProtectionSpace {
            URLProtectionSpace(host: host, port: port, protocol: "https", realm: nil, authenticationMethod: NSURLAuthenticationMethodClientCertificate)
        }
        let credential = try XCTUnwrap(ClientIdentity.credential(for: space("read.example.com", 443)))
        XCTAssertEqual(credential.certificates.count, 1)
        XCTAssertNil(ClientIdentity.credential(for: space("read.example.com", 8443)))
        XCTAssertNil(ClientIdentity.credential(for: space("example.com", 443)))
        ClientIdentity.forget(unlessFor: "https://read.example.com")
        XCTAssertNotNil(ClientIdentity.credential(for: space("read.example.com", 443)))
        ClientIdentity.forget(unlessFor: "https://other.example.com")
        XCTAssertNil(ClientIdentity.credential(for: space("read.example.com", 443)))
    }

    func testTheCheckIsRefusedWithoutItAndPassesWithIt() async throws {
        let without = await StatusCheck.run(origin: server.origin, visit: TrustingVisit())
        XCTAssertEqual(without, .clientCertificate)
        try ClientIdentity.keep(Self.file("client-legacy"), password: "read", for: server.origin)
        let with = await StatusCheck.run(origin: server.origin, visit: TrustingVisit())
        XCTAssertEqual(with, .ok)
    }

    func testTheWebViewShowsThePageWithIt() async throws {
        try ClientIdentity.keep(Self.file("client-legacy"), password: "read", for: server.origin)
        let web = WKWebView(frame: .zero)
        let page = Page(done: expectation(description: "the page"))
        web.navigationDelegate = page
        web.load(URLRequest(url: URL(string: server.origin + "/")!))
        await fulfillment(of: [page.done], timeout: 30)
        XCTAssertNil(page.error)
        XCTAssertTrue(page.asked)
        XCTAssertEqual(web.title, "Read behind a certificate")
    }

    /// The app's own web view delegate, against a server that refuses: it says that the certificate is missing.
    func testTheAppSaysThatTheServerAsksForOne() async throws {
        var certificate = false
        var failed = false
        let shell = WebShell.Coordinator(origin: server.origin, failed: Binding(get: { failed }, set: { failed = $0 }),
                                         certificate: Binding(get: { certificate }, set: { certificate = $0 }), offline: .constant(false), onChangeServer: {})
        let web = WKWebView(frame: .zero)
        let page = Page(done: expectation(description: "the refusal"), shell: shell)
        web.navigationDelegate = page
        web.load(URLRequest(url: URL(string: server.origin + "/")!))
        await fulfillment(of: [page.done], timeout: 30)
        XCTAssertTrue(page.asked)
        XCTAssertTrue(failed)
        XCTAssertTrue(certificate, "\(String(describing: page.error))")
    }

    /// nginx takes the connection, asks, and refuses with a page.
    func testARefusalThatIsAPage() {
        let shell = WebShell.Coordinator(origin: "https://read.example.com", failed: .constant(false), certificate: .constant(false), offline: .constant(false), onChangeServer: {})
        func answer(_ host: String, _ status: Int) -> Bool {
            shell.refused(HTTPURLResponse(url: URL(string: "https://\(host)/")!, statusCode: status, httpVersion: nil, headerFields: nil)!)
        }
        XCTAssertFalse(answer("read.example.com", 400), "nobody asked for a certificate")
        let space = URLProtectionSpace(host: "read.example.com", port: 443, protocol: "https", realm: nil,
                                       authenticationMethod: NSURLAuthenticationMethodClientCertificate)
        let challenge = URLAuthenticationChallenge(protectionSpace: space, proposedCredential: nil, previousFailureCount: 0,
                                                   failureResponse: nil, error: nil, sender: Sender())
        shell.webView(WKWebView(), didReceive: challenge) { disposition, credential in
            XCTAssertEqual(disposition, .performDefaultHandling)
            XCTAssertNil(credential)
        }
        XCTAssertTrue(answer("read.example.com", 400))
        XCTAssertFalse(answer("read.example.com", 200))
        XCTAssertFalse(answer("example.com", 400))
    }

    private final class Sender: NSObject, URLAuthenticationChallengeSender {
        func use(_ credential: URLCredential, for challenge: URLAuthenticationChallenge) {}
        func continueWithoutCredential(for challenge: URLAuthenticationChallenge) {}
        func cancel(_ challenge: URLAuthenticationChallenge) {}
    }

    /// The test server's own certificate is trusted here, and only here.
    private final class TrustingVisit: StatusCheck.Visit {
        override func urlSession(_ session: URLSession, task: URLSessionTask, didReceive challenge: URLAuthenticationChallenge,
                                 completionHandler: @escaping (URLSession.AuthChallengeDisposition, URLCredential?) -> Void) {
            if let trust = challenge.protectionSpace.serverTrust { return completionHandler(.useCredential, URLCredential(trust: trust)) }
            super.urlSession(session, task: task, didReceive: challenge, completionHandler: completionHandler)
        }
    }

    private final class Page: NSObject, WKNavigationDelegate {
        let done: XCTestExpectation
        var asked = false
        var error: Error?
        /// Told everything but the test server's trust.
        let shell: WebShell.Coordinator?
        init(done: XCTestExpectation, shell: WebShell.Coordinator? = nil) {
            self.done = done
            self.shell = shell
        }

        func webView(_ webView: WKWebView, didReceive challenge: URLAuthenticationChallenge,
                     completionHandler: @escaping (URLSession.AuthChallengeDisposition, URLCredential?) -> Void) {
            if let trust = challenge.protectionSpace.serverTrust { return completionHandler(.useCredential, URLCredential(trust: trust)) }
            if ClientIdentity.asked(challenge) { asked = true }
            if let shell { return shell.webView(webView, didReceive: challenge, completionHandler: completionHandler) }
            guard let credential = ClientIdentity.credential(for: challenge.protectionSpace) else {
                return completionHandler(.performDefaultHandling, nil)
            }
            completionHandler(.useCredential, credential)
        }

        func webView(_ webView: WKWebView, decidePolicyFor response: WKNavigationResponse,
                     decisionHandler: @escaping (WKNavigationResponsePolicy) -> Void) {
            guard let shell else { return decisionHandler(.allow) }
            shell.webView(webView, decidePolicyFor: response, decisionHandler: decisionHandler)
        }

        func webView(_ webView: WKWebView, didFinish navigation: WKNavigation!) { done.fulfill() }
        func webView(_ webView: WKWebView, didFailProvisionalNavigation navigation: WKNavigation!, withError error: Error) {
            self.error = error
            shell?.webView(webView, didFailProvisionalNavigation: navigation, withError: error)
            done.fulfill()
        }
    }

    /// An https server on this device that takes only a connection with the test phone's certificate.
    private final class Server {
        private let listener: NWListener
        private static let queue = DispatchQueue(label: "test-server")
        var origin: String { "https://localhost:\(listener.port!.rawValue)" }

        private init(_ listener: NWListener) { self.listener = listener }

        static func start(identity: SecIdentity) async throws -> Server {
            let tls = NWProtocolTLS.Options()
            let options = tls.securityProtocolOptions
            sec_protocol_options_set_local_identity(options, sec_identity_create(identity)!)
            sec_protocol_options_set_peer_authentication_required(options, true)
            sec_protocol_options_set_verify_block(options, { _, trust, answer in
                let chain = SecTrustCopyCertificateChain(sec_trust_copy_ref(trust).takeRetainedValue()) as? [SecCertificate]
                answer(chain?.first.flatMap { SecCertificateCopySubjectSummary($0) as String? } == "Read test phone")
            }, queue)
            let listener = try NWListener(using: NWParameters(tls: tls))
            listener.newConnectionHandler = { connection in
                connection.start(queue: queue)
                connection.receive(minimumIncompleteLength: 1, maximumLength: 64_000) { data, _, _, _ in
                    let status = data.map { String(decoding: $0, as: UTF8.self) }?.hasPrefix("GET /api/v1/status") == true
                    let body = status ? #"{"version":"test"}"# : "<title>Read behind a certificate</title>"
                    let head = "HTTP/1.1 200 OK\r\nContent-Type: \(status ? "application/json" : "text/html")\r\nContent-Length: \(body.utf8.count)\r\nConnection: close\r\n\r\n"
                    connection.send(content: Data((head + body).utf8), isComplete: true, completion: .contentProcessed { _ in })
                }
            }
            try await withCheckedThrowingContinuation { (ready: CheckedContinuation<Void, Error>) in
                listener.stateUpdateHandler = { state in
                    switch state {
                    case .ready: listener.stateUpdateHandler = nil; ready.resume()
                    case .failed(let error): listener.stateUpdateHandler = nil; ready.resume(throwing: error)
                    default: break
                    }
                }
                listener.start(queue: queue)
            }
            return Server(listener)
        }

        func stop() { listener.cancel() }
    }
}
