package app.opentodo.read

import android.os.Build
import android.view.View
import android.view.Window
import android.view.WindowInsetsController
import org.json.JSONObject

/**
 * The room of the system bars, in the colour of the page's canvas, with icons that can be read on it. The page tells
 * the colour whenever the theme changes (`bars` in web/src/appShell.ts), and the app keeps it for the next launch.
 */
object Bars {
    /** The colour of a `bars` message, as an opaque ARGB colour; null for any other message or a malformed one. */
    fun parse(message: String): Int? = try {
        val o = JSONObject(message)
        if (o.optInt("v") != 1 || o.optString("kind") != "bars") null else color(o.optString("color"))
    } catch (e: Exception) {
        null
    }

    /** `#rrggbb` as an opaque colour. */
    fun color(hex: String): Int? =
        if (Regex("#[0-9a-fA-F]{6}").matches(hex)) (0xFF000000 or hex.substring(1).toLong(16)).toInt() else null

    /** Dark icons go on a light colour: its relative luminance (WCAG) is above the middle grey's. */
    fun lightBackground(color: Int): Boolean {
        fun channel(c: Int): Double = (c / 255.0).let { if (it <= 0.03928) it / 12.92 else Math.pow((it + 0.055) / 1.055, 2.4) }
        val l = 0.2126 * channel(color shr 16 and 0xFF) + 0.7152 * channel(color shr 8 and 0xFF) + 0.0722 * channel(color and 0xFF)
        return l > 0.179
    }

    /** Paints the bars' room and chooses their icons. */
    fun apply(window: Window, room: View, color: Int) {
        room.setBackgroundColor(color)
        val light = lightBackground(color)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            val both = WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS or WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS
            window.insetsController?.setSystemBarsAppearance(if (light) both else 0, both)
        } else {
            @Suppress("DEPRECATION")
            val both = View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR or View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR
            val decor = window.decorView
            @Suppress("DEPRECATION")
            decor.systemUiVisibility = if (light) decor.systemUiVisibility or both else decor.systemUiVisibility and both.inv()
        }
    }
}
