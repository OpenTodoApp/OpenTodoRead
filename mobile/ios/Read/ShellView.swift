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
    @State private var reload = 0
    @ObservedObject private var bars = Bars.shared

    var body: some View {
        ZStack {
            // The room of the status bar and the home indicator, in the page's colour once it told it.
            (bars.color ?? Color("LaunchBackground")).ignoresSafeArea()
            WebShell(origin: origin, pending: $model.pending, failed: $failed, reload: reload)
                .ignoresSafeArea(.container, edges: .bottom)
            if failed {
                VStack(spacing: 12) {
                    Text(word("shell.unreachable")).font(.title2)
                    Text(origin).font(.subheadline).foregroundStyle(.secondary)
                    Button(word("shell.tryAgain")) { failed = false; reload += 1 }
                        .buttonStyle(.borderedProminent)
                        .frame(minHeight: 44)
                    Button(word("shell.changeServer")) { model.changeServer() }
                        .frame(minHeight: 44)
                }
                .padding(24)
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .background(Color("LaunchBackground").ignoresSafeArea())
            }
        }
    }
}

struct WebShell: UIViewRepresentable {
    let origin: String
    @Binding var pending: URL?
    @Binding var failed: Bool
    let reload: Int

    func makeCoordinator() -> Coordinator { Coordinator(origin: origin, failed: $failed) }

    func makeUIView(context: Context) -> WKWebView {
        let config = WKWebViewConfiguration()
        config.websiteDataStore = .default()
        config.allowsInlineMediaPlayback = true
        config.applicationNameForUserAgent = "OpenTodoRead-iOS/" + (Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? "dev")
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
            web.load(URLRequest(url: url))
            DispatchQueue.main.async { pending = nil }
        }
        if reload != context.coordinator.lastReload {
            context.coordinator.lastReload = reload
            if web.url == nil { web.load(URLRequest(url: URL(string: origin + "/")!)) } else { web.reload() }
        }
    }

    @MainActor final class Coordinator: NSObject, WKNavigationDelegate, WKUIDelegate, WKScriptMessageHandler {
        static let bridge = "readApp"
        let origin: String
        let originURL: URL
        @Binding var failed: Bool
        weak var web: WKWebView? {
            didSet { saver = DownloadSaver(presenter: { [weak self] in self?.top() }) }
        }
        var lastReload = 0
        private var saver: DownloadSaver?

        /// The view controller a save sheet is shown from: the topmost one over the web view.
        private func top() -> UIViewController? {
            var c = web?.window?.rootViewController
            while let p = c?.presentedViewController { c = p }
            return c
        }

        init(origin: String, failed: Binding<Bool>) {
            self.origin = origin
            originURL = URL(string: origin)!
            _failed = failed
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
            case "signed-out":
                Today.save(nil)
                WidgetCenter.shared.reloadAllTimelines()
            case "bars":
                Bars.shared.show(message.body)
            default:
                break
            }
        }

        // MARK: Navigation

        func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction,
                     decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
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
            if let url = webView.url, Origin.same(url, originURL) { failed = false }
        }

        func webView(_ webView: WKWebView, didFailProvisionalNavigation navigation: WKNavigation!, withError error: Error) {
            // A link that was cancelled (to Safari) is no failure.
            if (error as NSError).code == NSURLErrorCancelled || (error as NSError).code == 102 { return }
            failed = true
        }

        func webViewWebContentProcessDidTerminate(_ webView: WKWebView) { webView.reload() }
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
