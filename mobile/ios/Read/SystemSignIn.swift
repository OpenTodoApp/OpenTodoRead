import CryptoKit
import Foundation

/// Signing in with the owner's provider in the system's browser, as OpenTodo's app does: providers refuse web views, and
/// the person's passkeys and other sign-ins are in Safari. The start route opens there with a challenge of the app's; the
/// server sends a code to `opentodoread://sso`, which the page in the web view exchanges, with the verifier, for the
/// session (internal/server/oidc_app.go). No WebKit types: the rules are tested on their own, with those of the Android app.
enum SystemSignIn {
    /// What tells the web app that this app can (web/src/signin.ts), in the user agent.
    static let mark = " SignIn/1"
    private static let host = "sso"
    private static let start = "/api/v1/oidc/start"
    private static let redeem = "/api/v1/oidc/app"

    /// What the app keeps while the browser is open.
    struct Pending: Equatable {
        let verifier: String
        let state: String
    }

    /// What the browser brought back. `cancelled` is the state alone, `invalid` not the answer to this sign-in.
    enum Outcome: Equatable { case code(String), error(String), cancelled, invalid }

    static func pending() -> Pending { Pending(verifier: token(), state: token()) }

    static func challenge(_ verifier: String) -> String { base64URL(Data(SHA256.hash(data: Data(verifier.utf8)))) }

    static func isStart(_ url: URL, server: URL) -> Bool { Origin.same(url, server) && url.path == start }

    static func startURL(_ server: String, _ p: Pending) -> URL {
        URL(string: "\(server)\(start)?app_challenge=\(challenge(p.verifier))&app_state=\(p.state)")!
    }

    /// A name given twice, counted once decoded, is refused, so that nothing depends on which one is read.
    static func outcome(_ url: URL, state: String) -> Outcome {
        guard url.scheme?.lowercased() == AppLink.scheme, url.host?.lowercased() == host,
              let items = URLComponents(url: url, resolvingAgainstBaseURL: false)?.queryItems,
              Set(items.map(\.name)).count == items.count else { return .invalid }
        func value(_ name: String) -> String? { items.first { $0.name == name }.map { $0.value ?? "" } }
        guard value("state") == state else { return .invalid }
        if let code = value("code") { return isToken(code) ? .code(code) : .invalid }
        if let error = value("error") { return isToken(error) ? .error(error) : .invalid }
        return .cancelled
    }

    /// Run by a page of the server, where the session's cookie belongs. Both values are plain tokens.
    static func redeemScript(code: String, verifier: String) -> String {
        """
        (async () => {
          let e = 'sso_failed';
          try {
            const r = await fetch('\(redeem)', { method: 'POST', headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ code: '\(code)', verifier: '\(verifier)' }) });
            if (r.ok) return location.replace('/');
            e = (await r.json()).error.code || e;
          } catch (_) {}
          location.replace('/?signin=' + encodeURIComponent(e));
        })();
        """
    }

    /// The sign-in page saying what went wrong.
    static func errorURL(_ server: String, _ code: String) -> URL { URL(string: "\(server)/?signin=\(code)")! }

    private static func isToken(_ s: String) -> Bool {
        (1...512).contains(s.count) && s.unicodeScalars.allSatisfy {
            $0.isASCII && CharacterSet.alphanumerics.contains($0) || $0 == "-" || $0 == "_"
        }
    }

    private static func token() -> String {
        base64URL(SymmetricKey(size: .bits256).withUnsafeBytes { Data($0) })
    }

    private static func base64URL(_ d: Data) -> String {
        d.base64EncodedString().replacingOccurrences(of: "+", with: "-").replacingOccurrences(of: "/", with: "_")
            .replacingOccurrences(of: "=", with: "")
    }
}
