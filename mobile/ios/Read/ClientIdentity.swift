import Foundation
import Security

/// The certificate a server asks of the phone itself (mutual TLS; spec phone-app, "A server that asks for a
/// certificate"). iOS gives an app no access to the certificates installed in Settings, which only Apple's apps can use
/// (QA1745), so the person gives the app their `.p12` file. Its key and certificates go in the app's own keychain, on
/// this device only; the file and its password are not kept. There is one, for one server, and no other certificate or
/// key of the app is in the keychain (the widget's is a password there), so forgetting it empties the app's identities, keys and certificates.
enum ClientIdentity {
    enum Problem: Error, Equatable { case password, unreadable, keychain }

    private static let serverKey = "certificateServer"
    private static let classes = [kSecClassIdentity, kSecClassKey, kSecClassCertificate]

    /// Keeps the certificate of a `.p12` file for a server, in place of the one before.
    static func keep(_ file: Data, password: String, for origin: String) throws {
        guard let server = URL(string: origin).map({ Origin.signature($0) }) else { throw Problem.unreadable }
        let (identity, chain) = try read(file, password: password)
        forget()
        guard add(identity) else { throw Problem.keychain }
        for certificate in chain { _ = add(certificate) }
        UserDefaults.standard.set(server, forKey: serverKey)
    }

    static func has(for origin: String) -> Bool {
        guard let url = URL(string: origin) else { return false }
        // A backup put back on a new phone brings the setting without the key.
        return UserDefaults.standard.string(forKey: serverKey) == Origin.signature(url) && item(kSecClassIdentity, limit: kSecMatchLimitOne) != nil
    }

    static func forget() {
        UserDefaults.standard.removeObject(forKey: serverKey)
        for c in classes { SecItemDelete([kSecClass: c] as CFDictionary) }
    }

    /// Forgets a certificate kept for another server, or by an install before this one: the keychain outlives the app.
    static func forget(unlessFor origin: String?) {
        if let origin, has(for: origin) { return }
        forget()
    }

    /// Whether a challenge asks for the phone's certificate.
    static func asked(_ challenge: URLAuthenticationChallenge) -> Bool {
        challenge.protectionSpace.authenticationMethod == NSURLAuthenticationMethodClientCertificate
    }

    /// The answer to a server that asks: the certificate, only for the very server it was given for.
    static func credential(for space: URLProtectionSpace) -> URLCredential? {
        guard space.authenticationMethod == NSURLAuthenticationMethodClientCertificate,
              let server = UserDefaults.standard.string(forKey: serverKey),
              Origin.signature(scheme: "https", host: space.host, port: space.port) == server,
              let identity = item(kSecClassIdentity, limit: kSecMatchLimitOne) else { return nil }
        let all = (item(kSecClassCertificate, limit: kSecMatchLimitAll) as? [SecCertificate]) ?? []
        // Asked again on every new connection, so nothing keeps it once it is forgotten.
        return URLCredential(identity: identity as! SecIdentity, certificates: path(of: identity as! SecIdentity, among: all),
                             persistence: .none)
    }

    // MARK: The file

    /// The key with its certificate, and the certificates that came with them.
    static func read(_ file: Data, password: String) throws -> (SecIdentity, [SecCertificate]) {
        var out: CFArray?
        let status = SecPKCS12Import(file as CFData, [kSecImportExportPassphrase: password] as CFDictionary, &out)
        if status == errSecAuthFailed || status == errSecPkcs12VerifyFailure { throw Problem.password }
        guard status == errSecSuccess,
              let first = (out as? [[String: Any]])?.first(where: { $0[kSecImportItemIdentity as String] != nil }),
              let identity = first[kSecImportItemIdentity as String] else { throw Problem.unreadable }
        return (identity as! SecIdentity, (first[kSecImportItemCertChain as String] as? [SecCertificate]) ?? [])
    }

    /// The intermediate certificates from the identity's own up to the root, which the server has: in order, as TLS
    /// wants them.
    static func path(of identity: SecIdentity, among all: [SecCertificate]) -> [SecCertificate] {
        var own: SecCertificate?
        guard SecIdentityCopyCertificate(identity, &own) == errSecSuccess, var last = own else { return [] }
        var path: [SecCertificate] = []
        while path.count < all.count, let issuer = SecCertificateCopyNormalizedIssuerSequence(last),
              let next = all.first(where: { SecCertificateCopyNormalizedSubjectSequence($0) == issuer }),
              SecCertificateCopyNormalizedIssuerSequence(next) != issuer {
            path.append(next)
            last = next
        }
        return path
    }

    // MARK: The keychain

    /// Usable once the phone was unlocked after it started, so that sound goes on with the screen locked; never in a
    /// backup or on another device.
    private static func add(_ ref: CFTypeRef) -> Bool {
        let status = SecItemAdd([kSecValueRef: ref, kSecAttrAccessible: kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly] as [CFString: Any] as CFDictionary, nil)
        return status == errSecSuccess || status == errSecDuplicateItem
    }

    private static func item(_ kind: CFString, limit: CFString) -> CFTypeRef? {
        var out: CFTypeRef?
        let query = [kSecClass: kind, kSecReturnRef: true, kSecMatchLimit: limit] as [CFString: Any] as CFDictionary
        return SecItemCopyMatching(query, &out) == errSecSuccess ? out : nil
    }
}
