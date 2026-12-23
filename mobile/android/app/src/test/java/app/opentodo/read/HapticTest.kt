package app.opentodo.read

import android.view.HapticFeedbackConstants
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class HapticTest {
    @Test
    fun playsTheFeelOfAHapticMessage() {
        assertEquals(HapticFeedbackConstants.CONTEXT_CLICK, Haptic.parse("""{"v":1,"kind":"haptic","feel":"tick"}""", 34))
        assertEquals(HapticFeedbackConstants.CONFIRM, Haptic.parse("""{"v":1,"kind":"haptic","feel":"success"}""", 34))
        assertEquals(HapticFeedbackConstants.CLOCK_TICK, Haptic.parse("""{"v":1,"kind":"haptic","feel":"selection"}""", 34))
    }

    @Test
    fun anUnknownFeelIsATickAndOlderPhonesHaveNoConfirm() {
        assertEquals(HapticFeedbackConstants.CONTEXT_CLICK, Haptic.parse("""{"v":1,"kind":"haptic","feel":"boom"}""", 34))
        assertEquals(HapticFeedbackConstants.CONTEXT_CLICK, Haptic.parse("""{"v":1,"kind":"haptic","feel":"success"}""", 29))
    }

    @Test
    fun ignoresOtherMessages() {
        assertNull(Haptic.parse("""{"v":1,"kind":"bars","color":"#ffffff"}""", 34))
        assertNull(Haptic.parse("""{"v":2,"kind":"haptic","feel":"tick"}""", 34))
        assertNull(Haptic.parse("not json", 34))
    }
}
