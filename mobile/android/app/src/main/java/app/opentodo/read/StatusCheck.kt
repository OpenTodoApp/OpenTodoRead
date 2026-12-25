package app.opentodo.read

import java.net.ConnectException
import java.net.HttpURLConnection
import java.net.NoRouteToHostException
import java.net.SocketTimeoutException
import java.net.URL
import java.net.UnknownHostException
import java.security.cert.CertificateException
import javax.net.ssl.HttpsURLConnection
import javax.net.ssl.SSLException
import org.json.JSONObject

/**
 * The setup check, as OpenTodo's HealthCheck: `GET <origin>/api/v1/status` must answer Read's status, a JSON object with
 * its version. Anything else is named: no answer, an untrusted certificate, a server that asks for the phone's own
 * certificate, or not Read.
 */
object StatusCheck {
    enum class Outcome { OK, NO_NETWORK, UNTRUSTED, CLIENT_CERT, NOT_READ }

    /** A status answer: 200 and JSON with a version. A proxy that asks for the phone's certificate may refuse only
     * after the connection, with a page (nginx's 400). */
    fun classify(status: Int, body: String?, asked: Boolean = false): Outcome {
        if (asked && status in setOf(400, 401, 403)) return Outcome.CLIENT_CERT
        if (status != 200 || body == null) return Outcome.NOT_READ
        return try {
            if (JSONObject(body).has("version")) Outcome.OK else Outcome.NOT_READ
        } catch (e: Exception) {
            Outcome.NOT_READ
        }
    }

    /** A connection that failed: certificate problems apart from everything else. [asked]: the server asked for the
     * phone's certificate before the connection ended, which is how one without a good answer is refused. */
    fun classify(error: Throwable, asked: Boolean = false): Outcome {
        if (generateSequence(error) { it.cause }.any { it is CertificateException }) return Outcome.UNTRUSTED
        if (asked && generateSequence(error) { it.cause }.none { it is SocketTimeoutException }) return Outcome.CLIENT_CERT
        var e: Throwable? = error
        while (e != null) {
            if (e is SSLException) return Outcome.UNTRUSTED
            if (e is UnknownHostException || e is ConnectException || e is NoRouteToHostException || e is SocketTimeoutException) return Outcome.NO_NETWORK
            e = e.cause
        }
        return Outcome.NO_NETWORK
    }

    /** Asks the server, with the certificate chosen for it if any; call it off the main thread. */
    fun run(origin: String, offering: Offering = Offering(null)): Outcome = try {
        val c = URL("$origin/api/v1/status").openConnection() as HttpURLConnection
        if (c is HttpsURLConnection) c.sslSocketFactory = offering.socketFactory()
        c.connectTimeout = 8000
        c.readTimeout = 8000
        c.instanceFollowRedirects = false
        c.setRequestProperty("Accept", "application/json")
        try {
            val code = c.responseCode
            val body = if (code == 200) c.inputStream.bufferedReader().use { it.readText().take(64_000) } else null
            classify(code, body, offering.asked)
        } finally {
            c.disconnect()
        }
    } catch (e: Exception) {
        classify(e, offering.asked)
    }
}
