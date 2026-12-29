package app.opentodo.read

import org.json.JSONObject

/**
 * Today's five as the web app last told them (bridge version 1, `kind: "today"`; web/src/appShell.ts), or the server when
 * the widget asked (WidgetServer): what the
 * home-screen widget shows. Titles and sources only, kept in the app's private storage, emptied on sign-out and on a
 * change of server.
 */
data class Today(val picks: List<Pick>) {
    data class Pick(val id: Long, val title: String, val source: String, val minutes: Int, val read: Boolean)

    /** The ones still to read. */
    val left: Int get() = picks.count { !it.read }

    companion object {
        /** At most this many rows: the five, and room for a sixth if the person asked for one more. */
        const val ROWS = 5

        /** A bridge message from the page; null for anything else, so a page can never break the widget. */
        fun parse(message: String): Today? = try {
            val o = JSONObject(message)
            if (o.optInt("v") != 1 || o.optString("kind") != "today") null
            else {
                val a = o.getJSONArray("picks")
                Today((0 until minOf(a.length(), ROWS)).map { i ->
                    val p = a.getJSONObject(i)
                    Pick(p.getLong("id"), p.getString("title").take(300), p.optString("source").take(100), p.optInt("minutes"), p.optBoolean("read"))
                })
            }
        } catch (e: Exception) {
            null
        }

        /** The kind of a bridge message ("today", "signed-out"), or null. */
        fun kind(message: String): String? = try {
            JSONObject(message).takeIf { it.optInt("v") == 1 }?.optString("kind")?.takeIf { it.isNotEmpty() }
        } catch (e: Exception) {
            null
        }
    }
}
