package app.opentodo.read

import android.annotation.SuppressLint
import android.view.HapticFeedbackConstants
import org.json.JSONObject

/**
 * The small feedback the page asks for (`haptic` in web/src/appShell.ts), as OpenTodo's shell gives it: a tick when a
 * card is put off or skipped, held or pulled far enough to refresh, a confirmation when an article is kept, a click when
 * a place is chosen in the tab bar. The web view plays it, so it needs no permission and follows the phone's setting
 * for touch feedback. A feel this app does not know plays the tick, so a newer page never fails.
 */
object Haptic {
    /** The feedback of a `haptic` message on API level [sdk]; null for any other message. */
    fun parse(message: String, sdk: Int): Int? = try {
        val o = JSONObject(message)
        if (o.optInt("v") != 1 || o.optString("kind") != "haptic") null else constant(o.optString("feel"), sdk)
    } catch (e: Exception) {
        null
    }

    /** The `HapticFeedbackConstants` value of a feel; the tick's for one this app does not know. */
    @SuppressLint("InlinedApi")
    fun constant(feel: String, sdk: Int): Int = when (feel) {
        // CONFIRM exists from Android 11 (API 30).
        "success" -> if (sdk >= 30) HapticFeedbackConstants.CONFIRM else HapticFeedbackConstants.CONTEXT_CLICK
        "selection" -> HapticFeedbackConstants.CLOCK_TICK
        else -> HapticFeedbackConstants.CONTEXT_CLICK
    }
}
