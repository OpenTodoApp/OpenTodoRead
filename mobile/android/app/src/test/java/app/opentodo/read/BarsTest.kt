package app.opentodo.read

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class BarsTest {
    @Test
    fun readsTheColourOfABarsMessage() {
        assertEquals(0xFFF6F7F9.toInt(), Bars.parse("""{"v":1,"kind":"bars","color":"#f6f7f9"}"""))
    }

    @Test
    fun ignoresOtherMessagesAndBadColours() {
        assertNull(Bars.parse("""{"v":1,"kind":"today","picks":[]}"""))
        assertNull(Bars.parse("""{"v":2,"kind":"bars","color":"#ffffff"}"""))
        assertNull(Bars.parse("""{"v":1,"kind":"bars","color":"red"}"""))
        assertNull(Bars.parse("""{"v":1,"kind":"bars","color":"#ffffff00"}"""))
        assertNull(Bars.parse("not json"))
    }

    @Test
    fun darkIconsOnlyOnALightColour() {
        assertTrue(Bars.lightBackground(Bars.color("#f6f7f9")!!))
        assertTrue(Bars.lightBackground(Bars.color("#fbf1c7")!!)) // Gruvbox light
        assertFalse(Bars.lightBackground(Bars.color("#0b0f19")!!))
        assertFalse(Bars.lightBackground(Bars.color("#282828")!!)) // Gruvbox dark
    }
}
