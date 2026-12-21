package app.opentodo.read

import java.net.ConnectException
import java.net.HttpURLConnection
import java.net.NoRouteToHostException
import java.net.SocketTimeoutException
import java.net.URL
import java.net.UnknownHostException
import javax.net.ssl.SSLException
import org.json.JSONObject

/**
 * The setup check, as OpenTodo's HealthCheck: `GET <origin>/api/v1/status` must answer Read's status, a JSON object with
 * its version. Anything else is named: no answer, an untrusted certificate, or not Read.
 */
object StatusCheck {
    enum class Outcome { OK, NO_NETWORK, UNTRUSTED, NOT_READ }

    /** A status answer: 200 and JSON with a version. */
    fun classify(status: Int, body: String?): Outcome {
        if (status != 200 || body == null) return Outcome.NOT_READ
        return try {
            if (JSONObject(body).has("version")) Outcome.OK else Outcome.NOT_READ
        } catch (e: Exception) {
            Outcome.NOT_READ
        }
    }

    /** A connection that failed: certificate problems apart from everything else. */
    fun classify(error: Throwable): Outcome {
        var e: Throwable? = error
        while (e != null) {
            if (e is SSLException) return Outcome.UNTRUSTED
            if (e is UnknownHostException || e is ConnectException || e is NoRouteToHostException || e is SocketTimeoutException) return Outcome.NO_NETWORK
            e = e.cause
        }
        return Outcome.NO_NETWORK
    }

    /** Asks the server; call it off the main thread. */
    fun run(origin: String): Outcome = try {
        val c = URL("$origin/api/v1/status").openConnection() as HttpURLConnection
        c.connectTimeout = 8000
        c.readTimeout = 8000
        c.instanceFollowRedirects = false
        c.setRequestProperty("Accept", "application/json")
        try {
            val code = c.responseCode
            val body = if (code == 200) c.inputStream.bufferedReader().use { it.readText().take(64_000) } else null
            classify(code, body)
        } finally {
            c.disconnect()
        }
    } catch (e: Exception) {
        classify(e)
    }
}
