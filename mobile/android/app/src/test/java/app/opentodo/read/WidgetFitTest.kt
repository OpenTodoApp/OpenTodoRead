package app.opentodo.read

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class WidgetFitTest {
    private val five = (1L..5L).map { Today.Pick(it, "Title $it", "Source", 4, it == 1L) }

    @Test
    fun theFiveFitInFourByThree() {
        // A Pixel 10a's 4 by 3 widget.
        assertEquals(WidgetFit(true, five), WidgetFit.of(five, 313, 1f))
    }

    @Test
    fun theSourcesAreThereWhenThereIsRoom() {
        assertEquals(WidgetFit(false, five), WidgetFit.of(five, 420, 1f))
        assertEquals(WidgetFit(false, five.take(3)), WidgetFit.of(five.take(3), 313, 1f))
    }

    @Test
    fun theReadOnesGiveWayFirstInTheSameOrder() {
        assertEquals(listOf(2L, 3L, 4L, 5L), WidgetFit.of(five, 260, 1f).picks.map { it.id })
        assertEquals(listOf(2L), WidgetFit.of(five, 110, 1f).picks.map { it.id })
    }

    @Test
    fun largerTextTakesMoreRoom() {
        assertTrue(WidgetFit.of(five, 313, 1.5f).picks.size < 5)
    }

    @Test
    fun aHomeScreenThatSaysNoHeightShowsAll() {
        assertEquals(WidgetFit(true, five), WidgetFit.of(five, 0, 1f))
    }
}
