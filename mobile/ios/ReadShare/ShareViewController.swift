import UIKit
import UniformTypeIdentifiers

/// "Share to Read": a link or text from any app is left in the App Group, then the app opens on the web app's share
/// sheet (follow the site, what do I know about it, search). An extension cannot open its app through public API, so,
/// as OpenTodo's share extension does, the application's `open(_:options:completionHandler:)` is found through the
/// responder chain; if nothing answers, the page waits and opens the next time Read comes to the front.
final class ShareViewController: UIViewController {
    private var title_: String?
    private var text: String?
    private var url: String?
    private var pending = 0
    private var started = false
    private var finished = false

    override func viewDidLoad() {
        super.viewDidLoad()
        view.backgroundColor = .clear
    }

    override func viewDidAppear(_ animated: Bool) {
        super.viewDidAppear(animated)
        guard !started else { return }
        started = true
        let items = (extensionContext?.inputItems as? [NSExtensionItem]) ?? []
        let providers = items.flatMap { $0.attachments ?? [] }
        title_ = items.compactMap { $0.attributedTitle?.string }.first
        text = items.compactMap { $0.attributedContentText?.string }.first
        pending = providers.count
        if pending == 0 { return finish() }
        for provider in providers { load(provider) }
    }

    private func load(_ provider: NSItemProvider) {
        if provider.hasItemConformingToTypeIdentifier(UTType.url.identifier) {
            provider.loadItem(forTypeIdentifier: UTType.url.identifier, options: nil) { item, _ in
                let value = (item as? URL)?.absoluteString ?? (item as? String)
                self.done { if let value, self.url == nil { self.url = value } }
            }
        } else if provider.hasItemConformingToTypeIdentifier(UTType.plainText.identifier) {
            provider.loadItem(forTypeIdentifier: UTType.plainText.identifier, options: nil) { item, _ in
                let value = item as? String
                self.done { if let value, self.text == nil { self.text = value } }
            }
        } else {
            done {}
        }
    }

    private func done(_ work: @escaping () -> Void) {
        DispatchQueue.main.async {
            work()
            self.pending -= 1
            if self.pending <= 0 { self.finish() }
        }
    }

    private func finish() {
        // A link alone is the URL; everything else goes as text, as the web share target does.
        if url == nil, let t = text, t.range(of: "^https?://\\S+$", options: .regularExpression) != nil {
            url = t
            text = nil
        }
        Shared(title: title_, text: text, url: url).leave()
        open(AppLink.share) { [weak self] in self?.extensionContext?.completeRequest(returningItems: nil) }
    }

    /// The extension API has no way to open the containing app, and iOS 18 ignores the deprecated `openURL:`, so the
    /// application object's current method is called through its implementation. `done` runs once: when the open
    /// answers, or after a second if it never does.
    private func open(_ url: URL, done: @escaping () -> Void) {
        let once = { DispatchQueue.main.async { if !self.finished { self.finished = true; done() } } }
        typealias Open = @convention(c) (AnyObject, Selector, NSURL, NSDictionary, (@convention(block) (Bool) -> Void)?) -> Void
        let selector = NSSelectorFromString("openURL:options:completionHandler:")
        var responder: UIResponder? = self
        while let current = responder {
            if let app = current as? UIApplication, app.responds(to: selector) {
                let call = unsafeBitCast(app.method(for: selector), to: Open.self)
                call(app, selector, url as NSURL, NSDictionary(), { _ in once() })
                DispatchQueue.main.asyncAfter(deadline: .now() + 1, execute: once)
                return
            }
            responder = current.next
        }
        once()
    }
}
