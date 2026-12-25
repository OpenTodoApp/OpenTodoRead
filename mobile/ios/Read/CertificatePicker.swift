import SwiftUI
import UniformTypeIdentifiers

/// Choosing the certificate a server asks for: the `.p12` file, then its password.
struct CertificatePicker: ViewModifier {
    @Binding var isPresented: Bool
    let origin: String
    let done: () -> Void

    @State private var file: Data?
    @State private var asking = false
    @State private var failed = false
    @State private var password = ""
    @State private var message = ""

    func body(content: Content) -> some View {
        content
            .fileImporter(isPresented: $isPresented, allowedContentTypes: [.pkcs12]) { result in
                guard case .success(let url) = result else { return }
                file = read(url)
                password = ""
                message = word("certificate.passwordBody")
                if file == nil { failed = true } else { asking = true }
            }
            .alert(word("certificate.password"), isPresented: $asking) {
                SecureField(word("certificate.password"), text: $password)
                Button(word("certificate.use")) { use() }
                Button(word("certificate.cancel"), role: .cancel) { file = nil }
            } message: {
                Text(message)
            }
            .alert(word("certificate.unreadable"), isPresented: $failed) {
                Button(word("certificate.ok"), role: .cancel) {}
            }
    }

    private func read(_ url: URL) -> Data? {
        let scoped = url.startAccessingSecurityScopedResource()
        defer { if scoped { url.stopAccessingSecurityScopedResource() } }
        // A certificate is a few kilobytes: anything large is another file.
        guard let size = try? url.resourceValues(forKeys: [.fileSizeKey]).fileSize, size < 1_000_000 else { return nil }
        return try? Data(contentsOf: url)
    }

    private func use() {
        guard let file else { return }
        do {
            try ClientIdentity.keep(file, password: password, for: origin)
            self.file = nil
            password = ""
            done()
        } catch {
            password = ""
            let wrong = error as? ClientIdentity.Problem == .password
            if wrong { message = word("certificate.wrongPassword") } else { self.file = nil }
            // Once this alert has closed.
            DispatchQueue.main.asyncAfter(deadline: .now() + 0.4) { if wrong { asking = true } else { failed = true } }
        }
    }
}

extension View {
    func certificatePicker(isPresented: Binding<Bool>, origin: String, done: @escaping () -> Void) -> some View {
        modifier(CertificatePicker(isPresented: isPresented, origin: origin, done: done))
    }
}
