import AVFoundation
import XCTest
@testable import Read

final class ReadTests: XCTestCase {
    func testTheFiveTheWebAppSends() {
        let message: [String: Any] = ["v": 1, "kind": "today", "picks": [
            ["id": 1, "title": "One", "source": "Il Post", "minutes": 4, "read": true],
            ["id": 2, "title": "Two", "source": "Valigia Blu", "read": false],
        ]]
        let t = Today.parse(message)
        XCTAssertEqual(t?.picks, [Today.Pick(id: 1, title: "One", source: "Il Post", minutes: 4, read: true),
                                  Today.Pick(id: 2, title: "Two", source: "Valigia Blu", minutes: 0, read: false)])
        XCTAssertEqual(t?.left, 1)
        XCTAssertEqual(Today.kind(message), "today")
    }

    func testAtMostFiveRows() {
        let picks = (1...8).map { ["id": $0, "title": "T\($0)", "source": "S"] as [String: Any] }
        XCTAssertEqual(Today.parse(["v": 1, "kind": "today", "picks": picks])?.picks.count, Today.rows)
    }

    func testAnythingElseIsNothing() {
        XCTAssertNil(Today.parse(["v": 2, "kind": "today", "picks": []]))
        XCTAssertNil(Today.parse(["v": 1, "kind": "signed-out"]))
        XCTAssertNil(Today.parse("not an object"))
        XCTAssertNil(Today.parse(["v": 1, "kind": "today", "picks": [["title": "no id"]]]))
        XCTAssertEqual(Today.kind(["v": 1, "kind": "signed-out"]), "signed-out")
        XCTAssertNil(Today.kind(["kind": "today"]))
    }

    func testWhenTheWidgetAsks() {
        var rome = Calendar(identifier: .gregorian)
        rome.timeZone = TimeZone(identifier: "Europe/Rome")!
        func at(_ hour: Int, _ minute: Int = 0) -> Date { rome.date(from: DateComponents(year: 2026, month: 12, day: 29, hour: hour, minute: minute))! }
        XCTAssertFalse(WidgetServer.due(at(1), seen: nil, calendar: rome))
        XCTAssertTrue(WidgetServer.due(at(5), seen: at(0, 10), calendar: rome))
        XCTAssertTrue(WidgetServer.due(at(8), seen: nil, calendar: rome))
        XCTAssertFalse(WidgetServer.due(at(8, 5), seen: at(8), calendar: rome))
        XCTAssertEqual(WidgetServer.next(after: at(1), calendar: rome), at(5))
        XCTAssertEqual(WidgetServer.next(after: at(8), calendar: rome), at(9))
        XCTAssertNil(Today(picks: [], seen: at(8)).oldDay(at: at(23), calendar: rome))
        XCTAssertEqual(Today(picks: [], seen: at(8)).oldDay(at: at(24), calendar: rome), at(8))
        XCTAssertNil(Today(picks: []).oldDay(at: at(8), calendar: rome))
    }

    func testWhatTheServerSaysToTheWidget() {
        let now = Date()
        let body = Data(#"{"picks":[{"id":4,"title":"One","source":"Il Post","minutes":3,"read":true}]}"#.utf8)
        XCTAssertEqual(WidgetServer.read(status: 200, body: body, now: now),
                       .five(Today(picks: [Today.Pick(id: 4, title: "One", source: "Il Post", minutes: 3, read: true)], seen: now)))
        XCTAssertEqual(WidgetServer.read(status: 401, body: nil), .ended)
        XCTAssertEqual(WidgetServer.read(status: 200, body: Data("<html>".utf8)), .nothing)
        XCTAssertEqual(WidgetServer.read(status: 502, body: nil), .nothing)
    }

    func testWhatTheServerSaysToNotify() {
        let body = Data(#"{"on":true,"upTo":9,"news":[{"watcher":"w1","title":"SQLite","body":"Why (+2)","tag":"w1"},{"item":7,"title":"Il Post","body":"One","tag":"item-7"},{"source":"s1","title":"Il Post","body":"One (+4)","tag":"s1"}]}"#.utf8)
        XCTAssertEqual(News.read(status: 200, body: body), News.Said(on: true, upTo: 9, news: [
            News.Notice(title: "SQLite", body: "Why (+2)", tag: "w1", open: "/?watcher=w1"),
            News.Notice(title: "Il Post", body: "One", tag: "item-7", open: "/?item=7"),
            News.Notice(title: "Il Post", body: "One (+4)", tag: "s1", open: "/?source=s1"),
        ]))
        XCTAssertEqual(News.read(status: 200, body: Data(#"{"on":false,"upTo":0,"news":[]}"#.utf8))?.on, false)
        XCTAssertEqual(News.read(status: 401, body: nil)?.on, false)
        XCTAssertNil(News.read(status: 404, body: nil))
        XCTAssertNil(News.read(status: 200, body: Data("<html>".utf8)))
        XCTAssertNil(News.read(status: 200, body: Data(#"{"on":true,"upTo":1,"news":[{"title":"about nothing"}]}"#.utf8)))
    }

    func testAfterDaysAwayOnlyTheLastAreNotified() {
        let news = (1...50).map { #"{"item":\#($0),"title":"S","body":"T\#($0)","tag":"item-\#($0)"}"# }.joined(separator: ",")
        let said = News.read(status: 200, body: Data(#"{"on":true,"upTo":50,"news":[\#(news)]}"#.utf8))
        XCTAssertEqual(said?.news.count, News.most)
        XCTAssertEqual(said?.news.last?.body, "T50")
    }

    func testWhatThePageAsksOfNotifications() {
        XCTAssertEqual(News.parse(["v": 1, "kind": "notify", "want": "on"]), News.Want(want: "on", tag: ""))
        XCTAssertEqual(News.parse(["v": 1, "kind": "notify", "want": "seen", "tag": "item-7"]), News.Want(want: "seen", tag: "item-7"))
        XCTAssertNil(News.parse(["v": 2, "kind": "notify", "want": "on"]))
        XCTAssertNil(News.parse(["v": 1, "kind": "today", "picks": []]))
    }

    func testWhatThePageAsksOfTheVoice() {
        XCTAssertEqual(Voice.parse(["v": 1, "kind": "voice", "want": "voices"]), .voices)
        XCTAssertEqual(Voice.parse(["v": 1, "kind": "voice", "want": "say", "id": 3, "text": "Hello.", "voice": "x", "rate": 1.5]),
                       .say(id: 3, text: "Hello.", voice: "x", rate: 1.5))
        XCTAssertNil(Voice.parse(["v": 1, "kind": "voice", "want": "say", "id": 3, "text": "", "voice": "x"]))
        XCTAssertNil(Voice.parse(["v": 2, "kind": "voice", "want": "stop"]))
        XCTAssertEqual(Voice.rate(1), AVSpeechUtteranceDefaultSpeechRate)
        XCTAssertEqual(Voice.rate(9), AVSpeechUtteranceMaximumSpeechRate)
    }

    /// The silent switch silences every session but the one of what is listened to.
    @MainActor func testTheVoiceIsHeardInSilentMode() {
        let voice = Voice()
        voice.answer(.say(id: 1, text: "Hello.", voice: "", rate: 1))
        XCTAssertEqual(AVAudioSession.sharedInstance().category, .playback)
        voice.stop()
    }

    func testLinksOpenArticlesOnTheServer() {
        XCTAssertEqual(AppLink.path(AppLink.item(42)), "/?item=42")
        XCTAssertNil(AppLink.path(URL(string: "opentodoread://item/zero")!))
        XCTAssertNil(AppLink.path(URL(string: "https://example.com/item/4")!))
    }

    func testASharedPageOpensTheShareSheet() {
        let a = Shared(title: "A post", text: nil, url: "https://example.com/p?a=1&b=2").address(origin: "https://read.example.com")
        XCTAssertEqual(a?.absoluteString, "https://read.example.com/share?title=A%20post&url=https%3A%2F%2Fexample.com%2Fp%3Fa%3D1%26b%3D2")
        XCTAssertNil(Shared(title: nil, text: nil, url: nil).address(origin: "https://read.example.com"))
    }

    func testAddresses() {
        XCTAssertEqual(ServerAddress.parse("read.example.com"), .ok(origin: "https://read.example.com", insecure: false))
        XCTAssertEqual(ServerAddress.parse("http://192.168.1.4:8082"), .ok(origin: "http://192.168.1.4:8082", insecure: true))
        XCTAssertEqual(ServerAddress.parse("http://read.example.com"), .needsHttps(suggestion: "https://read.example.com"))
        XCTAssertEqual(ServerAddress.parse("not an address"), .invalid)
    }

    func testStatusAnswers() {
        XCTAssertEqual(StatusCheck.classify(status: 200, body: Data(#"{"version":"0.4.0"}"#.utf8)), .ok)
        XCTAssertEqual(StatusCheck.classify(status: 200, body: Data("<html>".utf8)), .notRead)
        XCTAssertEqual(StatusCheck.classify(status: 302, body: nil), .notRead)
        XCTAssertEqual(StatusCheck.classify(error: NSError(domain: NSURLErrorDomain, code: NSURLErrorServerCertificateUntrusted)), .untrusted)
        XCTAssertEqual(StatusCheck.classify(error: NSError(domain: NSURLErrorDomain, code: NSURLErrorCannotFindHost)), .noNetwork)
    }

    func testAServerThatAsksForACertificate() {
        func failed(_ code: Int, asked: Bool) -> StatusCheck.Outcome {
            StatusCheck.classify(error: NSError(domain: NSURLErrorDomain, code: code), asked: asked)
        }
        XCTAssertEqual(failed(NSURLErrorClientCertificateRequired, asked: false), .clientCertificate)
        XCTAssertEqual(failed(NSURLErrorSecureConnectionFailed, asked: true), .clientCertificate)
        XCTAssertEqual(failed(NSURLErrorSecureConnectionFailed, asked: false), .untrusted)
        XCTAssertEqual(failed(NSURLErrorServerCertificateUntrusted, asked: true), .untrusted)
        XCTAssertEqual(failed(NSURLErrorNetworkConnectionLost, asked: true), .clientCertificate)
        XCTAssertEqual(failed(NSURLErrorTimedOut, asked: true), .noNetwork)
        XCTAssertEqual(failed(NSURLErrorCannotConnectToHost, asked: true), .noNetwork)
        XCTAssertEqual(StatusCheck.classify(status: 400, body: nil, asked: true), .clientCertificate)
        XCTAssertEqual(StatusCheck.classify(status: 400, body: nil), .notRead)
        XCTAssertEqual(StatusCheck.classify(status: 200, body: Data(#"{"version":"1"}"#.utf8), asked: true), .ok)
    }

    func testFilesAreSavedOnlyFromTheServer() {
        let server = URL(string: "https://read.example.com")!
        XCTAssertTrue(Downloads.fromServer(URL(string: "https://read.example.com/api/v1/opml")!, server: server))
        XCTAssertTrue(Downloads.fromServer(URL(string: "blob:https://read.example.com/1b2c")!, server: server))
        XCTAssertFalse(Downloads.fromServer(URL(string: "https://example.com/file.zip")!, server: server))
        XCTAssertFalse(Downloads.fromServer(URL(string: "blob:https://example.com/1b2c")!, server: server))
        XCTAssertFalse(Downloads.saves(response: URL(string: "https://example.com/a")!, server: server, isAttachment: true, canShowMIMEType: true))
        XCTAssertTrue(Downloads.saves(response: URL(string: "https://read.example.com/api/v1/opml")!, server: server, isAttachment: true, canShowMIMEType: true))
    }

    func testSavedNamesStayInTheirFolder() {
        XCTAssertEqual(Downloads.fileName("opentodo-read.opml"), "opentodo-read.opml")
        XCTAssertEqual(Downloads.fileName("../../etc/passwd"), "passwd")
        XCTAssertEqual(Downloads.fileName(".."), "download")
    }

    func testTheBarsTakeTheCanvasColour() {
        XCTAssertEqual(Bars.parse(["v": 1, "kind": "bars", "color": "#F6F7F9"]), "#f6f7f9")
        XCTAssertNil(Bars.parse(["v": 1, "kind": "bars", "color": "red"]))
        XCTAssertNil(Bars.parse(["v": 1, "kind": "bars", "color": "#ffffff00"]))
        XCTAssertNil(Bars.parse(["v": 2, "kind": "bars", "color": "#ffffff"]))
        XCTAssertNil(Bars.parse(["v": 1, "kind": "today", "picks": []]))
    }

    func testDarkIconsOnlyOnALightCanvas() {
        XCTAssertTrue(Bars.lightBackground(Bars.rgb("#f6f7f9")!))
        XCTAssertTrue(Bars.lightBackground(Bars.rgb("#fbf1c7")!)) // Gruvbox light
        XCTAssertFalse(Bars.lightBackground(Bars.rgb("#0b0f19")!))
        XCTAssertFalse(Bars.lightBackground(Bars.rgb("#282828")!)) // Gruvbox dark
    }

    func testTheFeelOfAHapticMessage() {
        XCTAssertEqual(Haptics.parse(["v": 1, "kind": "haptic", "feel": "success"]), .success)
        XCTAssertEqual(Haptics.parse(["v": 1, "kind": "haptic", "feel": "selection"]), .selection)
        XCTAssertEqual(Haptics.parse(["v": 1, "kind": "haptic", "feel": "boom"]), .tick)
        XCTAssertNil(Haptics.parse(["v": 1, "kind": "bars", "color": "#ffffff"]))
        XCTAssertNil(Haptics.parse(["v": 2, "kind": "haptic", "feel": "tick"]))
    }

    func testWhatTheAppLastShowedIsKeptAndForgotten() {
        let url = FileManager.default.temporaryDirectory.appendingPathComponent("snapshot-test.webarchive")
        Snapshot.clear(at: url)
        XCTAssertNil(Snapshot.load(from: url))
        Snapshot.store(Data("page".utf8), at: url)
        XCTAssertEqual(Snapshot.load(from: url), Data("page".utf8))
        Snapshot.clear(at: url)
        XCTAssertNil(Snapshot.load(from: url))
    }

    func testAnArchiveThatEndsAfterSigningOutIsNotKept() {
        let url = FileManager.default.temporaryDirectory.appendingPathComponent("snapshot-late-test.webarchive")
        Snapshot.clear(at: url)
        let before = Snapshot.cleared
        Snapshot.store(Data("page".utf8), at: url, unlessClearedSince: before)
        XCTAssertEqual(Snapshot.load(from: url), Data("page".utf8))
        Snapshot.clear(at: url)
        Snapshot.store(Data("page".utf8), at: url, unlessClearedSince: before)
        XCTAssertNil(Snapshot.load(from: url))
    }
}
