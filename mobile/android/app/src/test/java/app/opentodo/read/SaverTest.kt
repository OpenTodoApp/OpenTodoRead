package app.opentodo.read

import org.junit.Assert.assertEquals
import org.junit.Test

class SaverTest {
    @Test
    fun namesStayInTheirFolder() {
        assertEquals("opentodo-read.opml", Saver.clean("opentodo-read.opml"))
        assertEquals("passwd", Saver.clean("../../etc/passwd"))
        assertEquals("download", Saver.clean(".."))
        assertEquals("a.zip", Saver.clean(" a.zip\u0007 "))
    }
}
