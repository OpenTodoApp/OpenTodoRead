package app.opentodo.read

import kotlin.math.max

/**
 * What of the five a widget of a given height shows, whole. With room, each has its title and its source; with less,
 * the sources go before any title does (compact). When not even the titles fit, the ones already read go first.
 */
data class WidgetFit(val compact: Boolean, val picks: List<Today.Pick>) {
    companion object {
        /** In dp, as in res/layout/widget_today.xml and widget_row1.xml: what is around the rows, and a row's least. */
        private const val AROUND = 28f + 32f
        const val ROW = 48f

        /** Two lines of a title and one of a source at the usual text size, with the space the font adds, and what is above and below. */
        private const val TITLE = 38f
        private const val SOURCE = 16f
        private const val PADDING = 12f
        const val COMPACT_PADDING = 4f

        /** [height] in dp as the home screen says it, 0 when it does not; [scale] is the person's text size. */
        fun of(picks: List<Today.Pick>, height: Int, scale: Float): WidgetFit {
            if (height <= 0) return WidgetFit(true, picks)
            val room = height - AROUND * max(1f, scale)
            if (picks.size * max(ROW, PADDING + (TITLE + SOURCE) * scale) <= room) return WidgetFit(false, picks)
            val rows = (room / max(ROW, 2 * COMPACT_PADDING + TITLE * scale)).toInt().coerceIn(1, Today.ROWS)
            val kept = picks.sortedBy { it.read }.take(rows).toSet()
            return WidgetFit(true, picks.filter { it in kept })
        }
    }
}
