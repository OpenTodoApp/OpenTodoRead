import AuthenticationServices
import SwiftUI
import UIKit
import WebKit
import WidgetKit

/// The server's web app in a WKWebView. Only its own origin opens inside; other links go to Safari. The page tells the
/// app today's five (the bridge, `readApp`), accepted only from the saved origin's main frame. The edge swipe goes
/// back in the web history, which closes an open article. When the server does not answer, a native page says so.
struct ShellView: View {
    let origin: String
    @EnvironmentObject var model: AppModel
    @State private var failed = false
    /// It failed because the server wants the phone's certificate, and has none or not a good one.
    @State private var certificate = false
    @State private var choosing = false
    @State private var offline = false
    @State private var reload = 0
    @ObservedObject private var bars = Bars.shared

    var body: some View {
        ZStack {
            // The room of the status bar and the home indicator, in the page's colour once it told it.
            (bars.color ?? Color("LaunchBackground")).ignoresSafeArea()
            WebShell(origin: origin, pending: $model.pending, failed: $failed, certificate: $certificate, offline: $offline, reload: reload, onChangeServer: { model.changeServer() })
                .ignoresSafeArea(.container, edges: .bottom)
            if offline && !failed {
                // The copy of what the app last showed, without a network: a note, and the way back.
                VStack {
                    Spacer()
                    HStack(spacing: 12) {
                        Image(systemName: "wifi.slash").accessibilityHidden(true)
                        Text(word("shell.lastSeen")).font(.subheadline).lineLimit(2)
                        Spacer(minLength: 0)
                        Button(word("shell.tryAgain")) { offline = false; reload += 1 }
                            .font(.subheadline.weight(.semibold))
                            .frame(minHeight: 44)
                    }
                    .padding(.horizontal, 16)
                    .background(.regularMaterial, in: RoundedRectangle(cornerRadius: 16, style: .continuous))
                    .padding(.horizontal, 12)
                    .padding(.bottom, 8)
                }
            }
            if failed {
                VStack(spacing: 12) {
                    Text(certificate ? word(ClientIdentity.has(for: origin) ? "certificate.refused" : "certificate.needed") : word("shell.unreachable"))
                        .font(certificate ? .body : .title2)
                        .multilineTextAlignment(.center)
                    Text(origin).font(.subheadline).foregroundStyle(.secondary)
                    if certificate {
                        Button(word("certificate.choose")) { choosing = true }
                            .buttonStyle(.borderedProminent)
                            .frame(minHeight: 44)
                        Button(word("shell.tryAgain")) { again() }
                            .frame(minHeight: 44)
                    } else {
                        Button(word("shell.tryAgain")) { again() }
                            .buttonStyle(.borderedProminent)
                            .frame(minHeight: 44)
                    }
                    Button(word("shell.changeServer")) { model.changeServer() }
                        .frame(minHeight: 44)
                }
                .padding(24)
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .background(Color("LaunchBackground").ignoresSafeArea())
            }
        }
        .certificatePicker(isPresented: $choosing, origin: origin) { again() }
    }

    private func again() {
        failed = false
        certificate = false
        offline = false
        reload += 1
    }
}

struct WebShell: UIViewRepresentable {
    let origin: String
    @Binding var pending: URL?
    @Binding var failed: Bool
    @Binding var certificate: Bool
    @Binding var offline: Bool
    let reload: Int
    let onChangeServer: () -> Void

    func makeCoordinator() -> Coordinator {
        Coordinator(origin: origin, failed: $failed, certificate: $certificate, offline: $offline, onChangeServer: onChangeServer)
    }

    func makeUIView(context: Context) -> WKWebView {
        let config = WKWebViewConfiguration()
        config.websiteDataStore = .default()
        config.allowsInlineMediaPlayback = true
        config.applicationNameForUserAgent = "OpenTodoRead-iOS/" + (Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? "dev") + SystemSignIn.mark + News.mark + Voice.mark + AppModel.serverMark
        // The bridge; the coordinator is held weakly so the web view does not keep it alive.
        config.userContentController.add(WeakHandler(context.coordinator), name: Coordinator.bridge)
        let web = WKWebView(frame: .zero, configuration: config)
        web.navigationDelegate = context.coordinator
        web.uiDelegate = context.coordinator
        web.allowsBackForwardNavigationGestures = true
        // A long press on a link is the app's own (a row's menu), not Safari's preview of the page.
        web.allowsLinkPreview = false
        web.isOpaque = false
        web.backgroundColor = .clear
        web.scrollView.contentInsetAdjustmentBehavior = .never
        #if DEBUG
        if #available(iOS 16.4, *) { web.isInspectable = true }
        #endif
        context.coordinator.web = web
        context.coordinator.lastReload = reload
        web.load(URLRequest(url: pending ?? URL(string: origin + "/")!))
        DispatchQueue.main.async { pending = nil }
        return web
    }

    func updateUIView(_ web: WKWebView, context: Context) {
        if let url = pending {
            context.coordinator.showingCopy = false
            web.load(URLRequest(url: url))
            DispatchQueue.main.async { pending = nil }
        }
        if reload != context.coordinator.lastReload {
            context.coordinator.lastReload = reload
            context.coordinator.showingCopy = false
            if web.url == nil || context.coordinator.wasCopy { web.load(URLRequest(url: URL(string: origin + "/")!)) } else { web.reload() }
        }
    }

    @MainActor final class Coordinator: NSObject, WKNavigationDelegate, WKUIDelegate, WKScriptMessageHandler {
        static let bridge = "readApp"
        let origin: String
        let originURL: URL
        @Binding var failed: Bool
        @Binding var certificate: Bool
        @Binding var offline: Bool
        /// The server asked for the phone's certificate since the app opened. Not kept by page: WebKit can tell of the
        /// question before the page's start, and a connection left open is not asked again.
        private var asked = false
        /// The page shown is the kept copy (Snapshot), not the server's.
        var showingCopy = false
        /// The last page loaded was the copy, so trying again loads the server's address, not the copy.
        var wasCopy = false
        private var loadingCopy = false
        private var savedAt = Date.distantPast
        weak var web: WKWebView? {
            didSet { saver = DownloadSaver(presenter: { [weak self] in self?.top() }) }
        }
        var lastReload = 0
        private var saver: DownloadSaver?
        private let onChangeServer: () -> Void
        /// Articles read aloud.
        private let voice = Voice()
        /// Signing in with the owner's provider, while Safari's sheet is open.
        private var signIn: ASWebAuthenticationSession?

        /// The view controller a save sheet is shown from: the topmost one over the web view.
        private func top() -> UIViewController? {
            var c = web?.window?.rootViewController
            while let p = c?.presentedViewController { c = p }
            return c
        }

        init(origin: String, failed: Binding<Bool>, certificate: Binding<Bool>, offline: Binding<Bool>, onChangeServer: @escaping () -> Void) {
            self.origin = origin
            self.onChangeServer = onChangeServer
            originURL = URL(string: origin)!
            _failed = failed
            _certificate = certificate
            _offline = offline
            super.init()
            voice.tell = { [weak self] detail in self?.answer("read-voice", detail) }
            NotificationCenter.default.addObserver(self, selector: #selector(leaving),
                                                   name: UIApplication.willResignActiveNotification, object: nil)
        }

        // MARK: What the app last showed (Snapshot)

        /// Keeps the page as the app leaves the screen, so that it opens on it without a network.
        @objc private func leaving() { keep() }

        private func keep(atMostEvery seconds: TimeInterval = 0) {
            guard let web, !showingCopy, Date().timeIntervalSince(savedAt) >= seconds else { return }
            savedAt = Date()
            Snapshot.save(web, server: originURL)
        }

        /// Shows the kept copy, without its scripts, when the server does not answer; false when there is none.
        private func showCopy(in web: WKWebView) -> Bool {
            guard let data = Snapshot.load() else { return false }
            loadingCopy = true
            showingCopy = true
            wasCopy = true
            offline = true
            web.load(data, mimeType: "application/x-webarchive", characterEncodingName: "utf-8", baseURL: originURL)
            return true
        }

        // MARK: The bridge (web/src/appShell.ts)

        func userContentController(_ controller: WKUserContentController, didReceive message: WKScriptMessage) {
            let frame = message.frameInfo
            let o = frame.securityOrigin
            guard frame.isMainFrame,
                  Origin.signature(scheme: o.protocol, host: o.host, port: o.port) == Origin.signature(originURL) else { return }
            switch Today.kind(message.body) {
            case "today":
                guard let today = Today.parse(message.body) else { return }
                Today.save(today)
                WidgetCenter.shared.reloadAllTimelines()
                wantWidgetKey()
                keep(atMostEvery: 60)
            case "signed-out":
                Today.save(nil)
                WidgetServer.forget()
                News.shared.off()
                askedKey = false
                Snapshot.clear()
                WidgetCenter.shared.reloadAllTimelines()
            case "bars":
                Bars.shared.show(message.body)
            case "haptic":
                if let feel = Haptics.parse(message.body) { Haptics.play(feel) }
            case "notify":
                if let ask = News.parse(message.body) { notify(ask) }
            case "voice":
                if let want = Voice.parse(message.body) { voice.answer(want) }
            case "server":
                // The person wants another server, from the demo or the sign-in page.
                voice.stop()
                onChangeServer()
            default:
                break
            }
        }

        /// An event on the page, with what it is about as JSON.
        private func answer(_ event: String, _ detail: [String: Any]) {
            guard let web, let json = try? JSONSerialization.data(withJSONObject: detail), let text = String(data: json, encoding: .utf8) else { return }
            web.evaluateJavaScript("dispatchEvent(new CustomEvent('\(event)', { detail: \(text) })); true")
        }

        /// What the page asks of the notifications, answered on the page (web/src/notify/app.ts).
        private func notify(_ ask: News.Want) {
            Task { [weak self] in
                guard let origin = self?.origin,
                      let said = await News.shared.answer(ask, origin: origin, makeKey: { await self?.makeKey() }) else { return }
                _ = try? await self?.web?.evaluateJavaScript("dispatchEvent(new CustomEvent('read-notify', { detail: '\(said)' })); true")
            }
        }

        /// The key was asked for since the app opened, so that the demo and older servers, which give none, are asked once.
        private var askedKey = false

        /// Has the page, which is signed in, get the widget its key. The app's own world runs it, which the page's scripts
        /// cannot see. A server that asks for a certificate cannot be asked by the widget, which has none.
        private func wantWidgetKey() {
            guard !askedKey, !showingCopy, WidgetServer.load()?.origin != origin, !ClientIdentity.has(for: origin) else { return }
            askedKey = true
            Task { [weak self] in await self?.makeKey() }
        }

        private func makeKey() async {
            guard let web, !showingCopy else { return }
            let key: String? = await withCheckedContinuation { done in
                web.callAsyncJavaScript(WidgetServer.make, arguments: [:], in: nil, in: .defaultClient) { result in
                    done.resume(returning: (try? result.get()) as? String)
                }
            }
            guard let key, key.hasPrefix(WidgetServer.prefix) else { return }
            // The widget has no certificate to offer: with one, the key is only for the app's notifications.
            WidgetServer.save(WidgetServer.Key(origin: origin, key: key, appOnly: ClientIdentity.has(for: origin) ? true : nil))
            WidgetCenter.shared.reloadAllTimelines()
        }

        // MARK: The certificate a server asks of the phone (ClientIdentity)

        func webView(_ webView: WKWebView, didReceive challenge: URLAuthenticationChallenge,
                     completionHandler: @escaping (URLSession.AuthChallengeDisposition, URLCredential?) -> Void) {
            guard ClientIdentity.asked(challenge) else { return completionHandler(.performDefaultHandling, nil) }
            let space = challenge.protectionSpace
            if Origin.signature(scheme: "https", host: space.host, port: space.port) == Origin.signature(originURL) { asked = true }
            guard let credential = ClientIdentity.credential(for: space) else { return completionHandler(.performDefaultHandling, nil) }
            completionHandler(.useCredential, credential)
        }

        /// Whether a load failed for want of a good certificate. A connection that drops after a certificate was offered
        /// is more likely the network's.
        private func wantsCertificate(_ error: Error) -> Bool {
            StatusCheck.classify(error: error, asked: asked) == .clientCertificate
                && !((error as NSError).code == NSURLErrorNetworkConnectionLost && ClientIdentity.has(for: origin))
        }

        /// Whether the server's answer is a proxy's refusal: a page, after it asked for a certificate (nginx's 400).
        func refused(_ response: URLResponse) -> Bool {
            guard asked, let url = response.url, Origin.same(url, originURL), let http = response as? HTTPURLResponse else { return false }
            return StatusCheck.refuses(http.statusCode)
        }

        private func showCertificate() {
            offline = false
            certificate = true
            failed = true
        }

        // MARK: Signing in with the owner's provider (SystemSignIn)

        private let anchor = SignInAnchor()

        private func beginSignIn() {
            guard signIn == nil else { return }
            let p = SystemSignIn.pending()
            let session = ASWebAuthenticationSession(url: SystemSignIn.startURL(origin, p), callbackURLScheme: AppLink.scheme) { [weak self] url, _ in
                DispatchQueue.main.async { self?.endSignIn(url, p) }
            }
            anchor.web = web
            session.presentationContextProvider = anchor
            signIn = session
            if !session.start() { signIn = nil }
        }

        /// The sheet closed. The code and its verifier go only to a page of the server.
        private func endSignIn(_ url: URL?, _ p: SystemSignIn.Pending) {
            signIn = nil
            guard let web, let url else { return }
            switch SystemSignIn.outcome(url, state: p.state) {
            case .code(let code):
                guard let at = web.url, Origin.same(at, originURL), !web.isLoading, !showingCopy else {
                    web.load(URLRequest(url: SystemSignIn.errorURL(origin, "sso_failed")))
                    return
                }
                web.evaluateJavaScript(SystemSignIn.redeemScript(code: code, verifier: p.verifier))
            case .error(let code):
                web.load(URLRequest(url: SystemSignIn.errorURL(origin, code)))
            case .cancelled, .invalid:
                break
            }
        }

        // MARK: Navigation

        func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction, preferences: WKWebpagePreferences,
                     decisionHandler: @escaping (WKNavigationActionPolicy, WKWebpagePreferences) -> Void) {
            // The kept copy is a picture of a page: its scripts would ask a server that does not answer.
            if action.targetFrame?.isMainFrame != false {
                preferences.allowsContentJavaScript = !loadingCopy
                loadingCopy = false
            }
            decide(action) { decisionHandler($0, preferences) }
        }

        private func decide(_ action: WKNavigationAction, decisionHandler: (WKNavigationActionPolicy) -> Void) {
            guard let url = action.request.url else { return decisionHandler(.cancel) }
            // A file the page saves (an anchor with `download`), from the server or its own `blob:` data.
            if action.shouldPerformDownload {
                return decisionHandler(Downloads.saves(action: url, server: originURL, shouldPerformDownload: true) ? .download : .cancel)
            }
            if url.scheme?.lowercased() == "blob" {
                return decisionHandler(Downloads.fromServer(url, server: originURL) ? .allow : .cancel)
            }
            // An article's embedded frames (a video, a post) load as they are; only the page itself is held to the server.
            if action.targetFrame?.isMainFrame == false { return decisionHandler(.allow) }
            if SystemSignIn.isStart(url, server: originURL) {
                decisionHandler(.cancel)
                return beginSignIn()
            }
            if Origin.same(url, originURL) || url.scheme == "about" { return decisionHandler(.allow) }
            openOutside(url)
            decisionHandler(.cancel)
        }

        /// The web and mail only: a page, or a frame inside an article, never starts another app by its own scheme.
        private func openOutside(_ url: URL) {
            if ["https", "http", "mailto"].contains(url.scheme?.lowercased() ?? "") { UIApplication.shared.open(url) }
        }

        /// `target="_blank"`: never a second web view; the server's pages open here, the rest in Safari.
        func webView(_ webView: WKWebView, createWebViewWith configuration: WKWebViewConfiguration,
                     for action: WKNavigationAction, windowFeatures: WKWindowFeatures) -> WKWebView? {
            if let url = action.request.url {
                if Origin.same(url, originURL) { webView.load(action.request) } else { openOutside(url) }
            }
            return nil
        }

        /// An answer of the server that is a file (OPML, the memory's export, a backup) is saved, not shown.
        func webView(_ webView: WKWebView, decidePolicyFor response: WKNavigationResponse,
                     decisionHandler: @escaping (WKNavigationResponsePolicy) -> Void) {
            if response.isForMainFrame, refused(response.response) {
                decisionHandler(.cancel)
                return showCertificate()
            }
            guard let url = response.response.url,
                  Downloads.saves(response: url, server: originURL, isAttachment: Downloads.isAttachment(response.response),
                                  canShowMIMEType: response.canShowMIMEType) else { return decisionHandler(.allow) }
            decisionHandler(.download)
        }

        func webView(_ webView: WKWebView, navigationAction: WKNavigationAction, didBecome download: WKDownload) {
            saver?.take(download)
        }

        func webView(_ webView: WKWebView, navigationResponse: WKNavigationResponse, didBecome download: WKDownload) {
            saver?.take(download)
        }

        func webView(_ webView: WKWebView, didFinish navigation: WKNavigation!) {
            guard let url = webView.url, Origin.same(url, originURL) else { return }
            voice.stop() // a page that is gone cannot pause it
            failed = false
            certificate = false
            if !showingCopy {
                offline = false
                wasCopy = false
            }
        }

        func webView(_ webView: WKWebView, didFailProvisionalNavigation navigation: WKNavigation!, withError error: Error) {
            // A link that was cancelled (to Safari) is no failure.
            if (error as NSError).code == NSURLErrorCancelled || (error as NSError).code == 102 { return }
            if wantsCertificate(error) { return showCertificate() }
            // Already on the copy, a link that needs the server stays where it is.
            if showingCopy { return }
            if !showCopy(in: webView) { failed = true }
        }

        func webViewWebContentProcessDidTerminate(_ webView: WKWebView) { webView.reload() }
    }

    /// The sheet signing in with the owner's provider is shown from the web view's window.
    final class SignInAnchor: NSObject, ASWebAuthenticationPresentationContextProviding {
        weak var web: WKWebView?
        func presentationAnchor(for session: ASWebAuthenticationSession) -> ASPresentationAnchor { web?.window ?? ASPresentationAnchor() }
    }

    /// WKUserContentController keeps its handlers strongly; this breaks the cycle with the coordinator.
    final class WeakHandler: NSObject, WKScriptMessageHandler {
        weak var target: WKScriptMessageHandler?
        init(_ target: WKScriptMessageHandler) { self.target = target }
        func userContentController(_ controller: WKUserContentController, didReceive message: WKScriptMessage) {
            target?.userContentController(controller, didReceive: message)
        }
    }
}
