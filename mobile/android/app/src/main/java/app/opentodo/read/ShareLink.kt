package app.opentodo.read

import java.net.URLEncoder

/**
 * The address a shared page opens in the web app: `/share?title=…&text=…`, the same the installed web app's share target
 * receives, so the web app's share sheet does the rest. Pure, so it is unit-tested.
 */
object ShareLink {
    fun of(origin: String, subject: String?, text: String?): String? {
        val t = text?.trim()?.take(2000).orEmpty()
        val s = subject?.trim()?.take(300).orEmpty()
        if (t.isEmpty() && s.isEmpty()) return null
        val q = buildList {
            if (s.isNotEmpty()) add("title=" + enc(s))
            if (t.isNotEmpty()) add("text=" + enc(t))
        }
        return "$origin/share?" + q.joinToString("&")
    }

    private fun enc(s: String) = URLEncoder.encode(s, "UTF-8").replace("+", "%20")
}
