package app.opentodo.read

import java.net.URI
import java.net.URLDecoder
import java.security.MessageDigest
import java.security.SecureRandom
import java.util.Base64

/**
 * Signing in with the owner's provider in the system's browser, as OpenTodo's app does: providers refuse web views, and
 * the person's passkeys and other sign-ins are in the browser. The start route opens there with a challenge of the
 * app's; the server sends a code to `opentodoread://sso`, which the page in the web view exchanges, with the verifier,
 * for the session (internal/server/oidc_app.go). No Android types, so the rules are tested on the JVM.
 */
object SystemSignIn {
    /** What tells the web app that this app can (web/src/signin.ts), in the user agent. */
    const val MARK = " SignIn/1"
    const val SCHEME = "opentodoread"
    private const val HOST = "sso"
    private const val START = "/api/v1/oidc/start"
    private const val REDEEM = "/api/v1/oidc/app"

    /** What the app keeps while the browser is open. */
    data class Pending(val verifier: String, val state: String)

    /** What the browser brought back. */
    sealed class Outcome {
        data class Code(val code: String) : Outcome()
        data class Error(val code: String) : Outcome()
        /** The state alone: the person cancelled. */
        object Cancelled : Outcome()
        /** Not the answer to this sign-in: any app can open the address. */
        object Invalid : Outcome()
    }

    private val random = SecureRandom()

    fun pending() = Pending(token(), token())

    fun challenge(verifier: String): String =
        b64(MessageDigest.getInstance("SHA-256").digest(verifier.toByteArray(Charsets.US_ASCII)))

    /** Whether a path of the server is the start route. */
    fun isStart(path: String?): Boolean = path == START

    fun startUrl(server: String, p: Pending): String =
        "$server$START?app_challenge=${challenge(p.verifier)}&app_state=${p.state}"

    /** A name given twice, counted once decoded, is refused, so that nothing depends on which one is read. */
    fun outcome(url: String, state: String): Outcome {
        val q = try {
            val uri = URI(url)
            if (!uri.scheme.equals(SCHEME, true) || !uri.host.equals(HOST, true)) return Outcome.Invalid
            uri.rawQuery.orEmpty().split('&').filter { it.isNotEmpty() }.map {
                URLDecoder.decode(it.substringBefore('='), "UTF-8") to URLDecoder.decode(it.substringAfter('=', ""), "UTF-8")
            }
        } catch (e: Exception) {
            return Outcome.Invalid
        }
        val values = q.toMap()
        if (values.size != q.size || values["state"] != state) return Outcome.Invalid
        val code = values["code"]
        val error = values["error"]
        return when {
            code != null -> if (isToken(code)) Outcome.Code(code) else Outcome.Invalid
            error != null -> if (isToken(error)) Outcome.Error(error) else Outcome.Invalid
            else -> Outcome.Cancelled
        }
    }

    /** Run by a page of the server, where the session's cookie belongs. Both values are plain tokens. */
    fun redeemScript(code: String, verifier: String): String = """
        (async () => {
          let e = 'sso_failed';
          try {
            const r = await fetch('$REDEEM', { method: 'POST', headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ code: '$code', verifier: '$verifier' }) });
            if (r.ok) return location.replace('/');
            e = (await r.json()).error.code || e;
          } catch (_) {}
          location.replace('/?signin=' + encodeURIComponent(e));
        })();
    """.trimIndent()

    /** The sign-in page saying what went wrong. */
    fun errorUrl(server: String, code: String): String = "$server/?signin=$code"

    /**
     * The one browser the sign-in opens in, so that no other app that takes https links sees it: the default one if it
     * has Custom Tabs, else the first that has them, else the default as it is.
     */
    fun browserFor(default: String?, browsers: List<String>, tabs: Set<String>): String? =
        default?.takeIf { it in tabs } ?: browsers.firstOrNull { it in tabs } ?: default

    private fun isToken(s: String): Boolean =
        s.length in 1..512 && s.all { it in 'A'..'Z' || it in 'a'..'z' || it in '0'..'9' || it == '-' || it == '_' }

    private fun token(): String = b64(ByteArray(32).also(random::nextBytes))

    private fun b64(b: ByteArray): String = Base64.getUrlEncoder().withoutPadding().encodeToString(b)
}
