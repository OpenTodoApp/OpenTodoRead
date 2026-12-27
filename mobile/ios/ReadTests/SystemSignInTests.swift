import XCTest
@testable import Read

final class SystemSignInTests: XCTestCase {
    /// The rules both apps share, which the Android app's SystemSignInTest reads too.
    private func rules() throws -> [String: Any] {
        let file = URL(fileURLWithPath: #filePath)
            .deletingLastPathComponent().deletingLastPathComponent().deletingLastPathComponent()
            .appendingPathComponent("android/app/src/test/resources/sign-in/system.json")
        return try XCTUnwrap(JSONSerialization.jsonObject(with: Data(contentsOf: file)) as? [String: Any])
    }

    private func each(_ key: String, _ check: (String, [String: Any]) throws -> Void) throws {
        let list = try XCTUnwrap(try rules()[key] as? [[String: Any]])
        XCTAssertFalse(list.isEmpty)
        for c in list { try check(try XCTUnwrap(c["url"] as? String), c) }
    }

    func testAChallengeIsTheVerifiersDigest() throws {
        let c = try XCTUnwrap(try rules()["challenge"] as? [String: String])
        XCTAssertEqual(SystemSignIn.challenge(try XCTUnwrap(c["verifier"])), c["challenge"])
        let p = SystemSignIn.pending()
        XCTAssertEqual(p.verifier.count, 43)
        XCTAssertNotEqual(p.state, SystemSignIn.pending().state)
        XCTAssertNotEqual(p.state, p.verifier)
    }

    func testOnlyTheServersStartRouteOpensInTheBrowser() throws {
        let r = try rules()
        let server = try XCTUnwrap(r["server"] as? String)
        try each("start") { url, c in
            XCTAssertEqual(SystemSignIn.isStart(try XCTUnwrap(URL(string: url)), server: try XCTUnwrap(URL(string: server))), c["start"] as? Bool, url)
        }
        let verifier = try XCTUnwrap((r["challenge"] as? [String: String])?["verifier"])
        let p = SystemSignIn.Pending(verifier: verifier, state: try XCTUnwrap(r["state"] as? String))
        XCTAssertEqual(SystemSignIn.startURL(server, p).absoluteString, r["startUrl"] as? String)
        XCTAssertEqual(SystemSignIn.errorURL(server, "sso_failed").absoluteString, r["errorUrl"] as? String)
    }

    func testOnlyTheAnswerToThisSignInCounts() throws {
        let state = try XCTUnwrap(try rules()["state"] as? String)
        try each("outcome") { url, c in
            let value = c["value"] as? String ?? ""
            let want: SystemSignIn.Outcome
            switch c["outcome"] as? String {
            case "code": want = .code(value)
            case "error": want = .error(value)
            case "cancelled": want = .cancelled
            default: want = .invalid
            }
            XCTAssertEqual(SystemSignIn.outcome(try XCTUnwrap(URL(string: url), url), state: state), want, url)
        }
    }

    func testBothAppsRunTheSameScript() throws {
        XCTAssertEqual(SystemSignIn.redeemScript(code: "abc", verifier: "ver"), try rules()["script"] as? String)
    }
}
