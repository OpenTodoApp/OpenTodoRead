import SwiftUI

/// The first start, as the Android app's: the server's address (https, or http only on the home network, said so),
/// checked against Read's status before it is kept; or the public demo, which needs no account.
struct SetupView: View {
    static let demo = "https://demo-read.open-todo.app"

    @EnvironmentObject var model: AppModel
    @State private var address = ""
    @State private var note = ""
    @State private var checking = false
    /// The server that asked for the phone's certificate, which the person can choose here.
    @State private var asking: String?
    @State private var choosing = false
    @FocusState private var focused: Bool

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                Text(word("setup.title")).font(.system(.largeTitle, design: .serif))
                Text(word("setup.body")).font(.body).foregroundStyle(.secondary)
                VStack(alignment: .leading, spacing: 6) {
                    Text(word("setup.address")).font(.subheadline)
                    TextField("read.example.com", text: $address)
                        .textFieldStyle(.roundedBorder)
                        .keyboardType(.URL)
                        .textContentType(.URL)
                        .textInputAutocapitalization(.never)
                        .autocorrectionDisabled()
                        .submitLabel(.go)
                        .focused($focused)
                        .onSubmit { check(address) }
                        .accessibilityLabel(word("setup.address"))
                }
                if !note.isEmpty {
                    Text(note).font(.subheadline).foregroundStyle(.secondary).accessibilityAddTraits(.updatesFrequently)
                }
                if asking != nil {
                    Button { choosing = true } label: {
                        Text(word("certificate.choose")).frame(maxWidth: .infinity, minHeight: 44)
                    }
                    .buttonStyle(.bordered)
                    .disabled(checking)
                }
                Button { check(address) } label: {
                    Text(checking ? word("setup.checking") : word("setup.connect")).frame(maxWidth: .infinity, minHeight: 44)
                }
                .buttonStyle(.borderedProminent)
                .disabled(checking || address.trimmingCharacters(in: .whitespaces).isEmpty)
                Button { address = SetupView.demo; check(SetupView.demo) } label: {
                    Text(word("setup.demo")).frame(maxWidth: .infinity, minHeight: 44)
                }
                .disabled(checking)
            }
            .padding(24)
            .frame(maxWidth: 520)
            .frame(maxWidth: .infinity)
        }
        .scrollDismissesKeyboard(.interactively)
        .background(Color("LaunchBackground").ignoresSafeArea())
        .certificatePicker(isPresented: $choosing, origin: asking ?? "") { if let asking { check(asking) } }
        .onAppear {
            if address.isEmpty, let o = Prefs.origin { address = o }
        }
    }

    private func check(_ text: String) {
        asking = nil
        switch ServerAddress.parse(text) {
        case .invalid:
            note = word("setup.invalid")
        case let .needsHttps(suggestion):
            note = String(format: word("setup.needsHttps"), suggestion)
        case let .ok(origin, insecure):
            note = insecure ? word("setup.insecure") : word("setup.checking")
            checking = true
            Task {
                let outcome = await StatusCheck.run(origin: origin)
                checking = false
                switch outcome {
                case .ok: model.connected(origin)
                case .noNetwork: note = word("setup.noNetwork")
                case .untrusted: note = word("setup.untrusted")
                case .clientCertificate:
                    note = word(ClientIdentity.has(for: origin) ? "certificate.refused" : "certificate.needed")
                    asking = origin
                case .notRead: note = word("setup.notRead")
                }
            }
        }
    }
}
