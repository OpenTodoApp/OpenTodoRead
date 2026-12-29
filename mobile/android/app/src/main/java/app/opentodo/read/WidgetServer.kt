package app.opentodo.read

import android.content.Context
import android.webkit.CookieManager
import java.net.HttpURLConnection
import java.net.URL
import java.time.Duration
import java.time.Instant
import java.time.ZonedDateTime
import java.util.concurrent.atomic.AtomicBoolean
import kotlin.concurrent.thread
import org.json.JSONObject

/**
 * The widget's own way to the server: a key that opens today's five and nothing else (internal/server/widget.go there),
 * made when the page is signed in and ended with it. A server without it, such as an older one, leaves the widget with
 * what the page told the app.
 */
object WidgetServer {
    const val PREFIX = "otw_"
    private const val PATH = "/api/v1/widget"

    /** The news of the morning choose the five, so nothing is asked in the night. */
    private const val MORNING = 5
    private val rest = Duration.ofMinutes(10)
    private val making = AtomicBoolean()

    /** Whether to ask at this moment, for five that came at [seen]: from the server, or from the page a moment ago. */
    fun due(now: ZonedDateTime, seen: Instant?): Boolean =
        now.hour >= MORNING && (seen == null || Duration.between(seen, now.toInstant()).abs() >= rest)

    /** What the server said: the five as the page would tell them, ENDED when the key opens nothing, null for anything else. */
    fun read(status: Int, body: String?): String? = when {
        status == HttpURLConnection.HTTP_UNAUTHORIZED -> ENDED
        status != HttpURLConnection.HTTP_OK || body == null -> null
        else -> try {
            JSONObject(body).put("v", 1).put("kind", "today").toString().takeIf { Today.parse(it) != null }
        } catch (e: Exception) {
            null
        }
    }

    const val ENDED = ""

    /** Asks for the five when it is time, and keeps them. Blocking, and within the ten seconds a widget has. */
    fun ask(c: Context) {
        val origin = Prefs.origin(c) ?: return
        val key = Prefs.widgetKey(c) ?: return
        if (!due(ZonedDateTime.now(), Prefs.seen(c))) return
        val language = c.resources.configuration.locales[0].language
        val said = call(c, "GET", "$origin$PATH/today?lang=$language", { setRequestProperty("Authorization", "Bearer $key") }, ::read) ?: return
        // Signed out, or on another server, while it answered.
        if (Prefs.origin(c) != origin || Prefs.widgetKey(c) != key) return
        if (said == ENDED) Prefs.setWidgetKey(c, null) else Prefs.setToday(c, said)
    }

    /** Has the server make the key, with the page's own sign-in, when there is none. Once at a time, off the main thread. */
    fun want(c: Context) {
        val origin = Prefs.origin(c) ?: return
        if (Prefs.widgetKey(c) != null || !making.compareAndSet(false, true)) return
        thread {
            val cookie = CookieManager.getInstance().getCookie(origin)
            val key = cookie?.let {
                call(c, "POST", "$origin$PATH/key", {
                    setRequestProperty("Cookie", it)
                    setRequestProperty("Origin", origin)
                }) { status, body -> if (status == 200 && body != null) JSONObject(body).optString("key").takeIf { k -> k.startsWith(PREFIX) } else null }
            }
            if (key != null && Prefs.origin(c) == origin) {
                Prefs.setWidgetKey(c, key)
                making.set(false)
            } // else not again until the app starts anew: the demo and older servers give none
        }
    }

    /** Leaving a server: its key ends there too, when it can be told. */
    fun end(c: Context) {
        val origin = Prefs.origin(c) ?: return
        val key = Prefs.widgetKey(c) ?: return
        Prefs.setWidgetKey(c, null)
        thread { call(c, "DELETE", "$origin$PATH/key", { setRequestProperty("Authorization", "Bearer $key") }) { _, _ -> null } }
    }

    private fun call(c: Context, method: String, url: String, prepare: HttpURLConnection.() -> Unit, read: (Int, String?) -> String?): String? = try {
        val h = URL(url).openConnection() as HttpURLConnection
        ClientCert.secure(c, h)
        h.requestMethod = method
        h.connectTimeout = 4000
        h.readTimeout = 5000
        h.instanceFollowRedirects = false // the key is for this server
        h.useCaches = false
        h.prepare()
        try {
            val status = h.responseCode
            read(status, if (status == 200) h.inputStream.bufferedReader().use { it.readText().take(64_000) } else null)
        } finally {
            h.disconnect()
        }
    } catch (e: Exception) {
        null
    }
}
