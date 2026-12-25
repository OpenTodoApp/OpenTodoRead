package app.opentodo.read

import android.app.Activity
import android.content.Context
import android.os.Handler
import android.os.Looper
import android.security.KeyChain
import android.webkit.ClientCertRequest
import android.webkit.WebView
import java.net.Socket
import java.net.URL
import java.net.URLConnection
import java.security.Principal
import java.security.PrivateKey
import java.security.cert.X509Certificate
import java.util.Locale
import java.util.concurrent.Executors
import javax.net.ssl.HttpsURLConnection
import javax.net.ssl.SSLContext
import javax.net.ssl.SSLEngine
import javax.net.ssl.SSLSocketFactory
import javax.net.ssl.TrustManager
import javax.net.ssl.X509ExtendedKeyManager

/**
 * The certificate a server asks of the phone itself (mutual TLS), as OpenTodo's ClientCerts: one the person installed
 * in Android's settings and chose for this server in Android's own picker. The app keeps only its name; Android gives
 * the key each time, and it never leaves Android's store. There is one, for one server.
 */
object ClientCert {
    private val io by lazy { Executors.newSingleThreadExecutor() }

    /** A certificate ready to offer. */
    class Offer(val alias: String, val key: PrivateKey, val chain: Array<X509Certificate>)

    /** The server a certificate is for: its host, lower-cased, and port. */
    fun server(host: String, port: Int): String = host.lowercase(Locale.ROOT) + ":" + (if (port > 0) port else 443)

    fun server(url: URL): String = server(url.host, url.port)

    /** The certificate chosen for a server, or null when there is none or Android no longer has it. Blocking. */
    fun offer(c: Context, server: String): Offer? {
        val alias = Prefs.certificate(c, server) ?: return null
        return try {
            val key = KeyChain.getPrivateKey(c, alias)
            val chain = KeyChain.getCertificateChain(c, alias)
            if (key != null && !chain.isNullOrEmpty()) Offer(alias, key, chain) else null
        } catch (e: Exception) {
            null
        }
    }

    /** One of the app's own requests, with the certificate chosen for its server. Blocking. */
    fun secure(c: Context, connection: URLConnection) {
        if (connection !is HttpsURLConnection) return
        val offer = offer(c, server(connection.url)) ?: return
        connection.sslSocketFactory = Offering(offer).socketFactory()
    }

    /** Android's picker for a server; [done] runs on the main thread once a certificate was chosen. */
    fun choose(activity: Activity, origin: String, done: () -> Unit) {
        val url = URL(origin)
        KeyChain.choosePrivateKeyAlias(activity, { alias ->
            if (alias != null) Handler(Looper.getMainLooper()).post {
                Prefs.setCertificate(activity, server(url), alias)
                // The web view keeps its last answer to a server until told otherwise.
                WebView.clearClientCertPreferences { if (!activity.isFinishing) done() }
            }
        }, null, null, url.host, if (url.port > 0) url.port else 443, null)
    }

    /** The web view was asked for the certificate: the one chosen for that server, or none. */
    fun answer(c: Context, request: ClientCertRequest) {
        val app = c.applicationContext
        io.execute {
            val offer = offer(app, server(request.host, request.port))
            if (offer != null) request.proceed(offer.key, offer.chain) else request.cancel()
        }
    }

    fun forget(c: Context) {
        Prefs.setCertificate(c, null, null)
        WebView.clearClientCertPreferences(null)
    }
}

/**
 * Offers one certificate, or none, when a server asks, and remembers that it asked. Trust stays the system's, with the
 * authorities the person installed.
 */
open class Offering(private val offer: ClientCert.Offer?) : X509ExtendedKeyManager() {
    @Volatile var asked = false
        private set

    /** The system's; the unit tests trust their own server. */
    protected open fun trust(): Array<TrustManager>? = null

    fun socketFactory(): SSLSocketFactory =
        SSLContext.getInstance("TLS").apply { init(arrayOf(this@Offering), trust(), null) }.socketFactory

    private fun choose(): String? {
        asked = true
        return offer?.alias
    }

    override fun chooseClientAlias(keyType: Array<out String>?, issuers: Array<out Principal>?, socket: Socket?): String? = choose()
    override fun chooseEngineClientAlias(keyType: Array<out String>?, issuers: Array<out Principal>?, engine: SSLEngine?): String? = choose()
    override fun getClientAliases(keyType: String?, issuers: Array<out Principal>?): Array<String>? = offer?.let { arrayOf(it.alias) }
    override fun getServerAliases(keyType: String?, issuers: Array<out Principal>?): Array<String>? = null
    override fun chooseServerAlias(keyType: String?, issuers: Array<out Principal>?, socket: Socket?): String? = null
    override fun getCertificateChain(alias: String?): Array<X509Certificate>? = offer?.takeIf { it.alias == alias }?.chain
    override fun getPrivateKey(alias: String?): PrivateKey? = offer?.takeIf { it.alias == alias }?.key
}
