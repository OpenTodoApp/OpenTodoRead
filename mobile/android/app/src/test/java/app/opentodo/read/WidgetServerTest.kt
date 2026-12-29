package app.opentodo.read

import java.time.ZonedDateTime
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class WidgetServerTest {
    private fun at(time: String) = ZonedDateTime.parse("2026-12-29T$time:00+01:00[Europe/Rome]")

    @Test
    fun asksFromTheMorningOnAndNotRightAfterThePageSaidThem() {
        assertFalse(WidgetServer.due(at("01:00"), null))
        assertFalse(WidgetServer.due(at("04:59"), at("00:10").toInstant()))
        assertTrue(WidgetServer.due(at("05:00"), at("00:10").toInstant()))
        assertTrue(WidgetServer.due(at("08:00"), null))
        assertFalse(WidgetServer.due(at("08:05"), at("08:00").toInstant()))
        // A phone whose clock was set back still asks.
        assertTrue(WidgetServer.due(at("08:00"), at("20:00").toInstant()))
    }

    @Test
    fun readsWhatTheServerSays() {
        val said = WidgetServer.read(200, """{"picks":[{"id":4,"title":"One","source":"Il Post","minutes":3,"read":true}]}""")!!
        assertEquals(listOf(Today.Pick(4, "One", "Il Post", 3, true)), Today.parse(said)!!.picks)
        assertEquals(WidgetServer.ENDED, WidgetServer.read(401, null))
        assertNull(WidgetServer.read(200, "<html>"))
        assertNull(WidgetServer.read(200, """{"picks":[{"title":"no id"}]}"""))
        assertNull(WidgetServer.read(502, null))
    }
}
