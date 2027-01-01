package app.opentodo.read

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class TodayTest {
    @Test
    fun readsTheFiveTheWebAppSends() {
        val t = Today.parse(
            """{"v":1,"kind":"today","picks":[{"id":1,"title":"One","source":"Il Post","minutes":4,"read":true},{"id":2,"title":"Two","source":"Valigia Blu","read":false}]}""",
        )!!
        assertEquals(listOf(Today.Pick(1, "One", "Il Post", 4, true), Today.Pick(2, "Two", "Valigia Blu", 0, false)), t.picks)
        assertEquals(1, t.left)
    }

    @Test
    fun keepsAtMostFiveRows() {
        val picks = (1..8).joinToString(",") { """{"id":$it,"title":"T$it","source":"S"}""" }
        assertEquals(Today.ROWS, Today.parse("""{"v":1,"kind":"today","picks":[$picks]}""")!!.picks.size)
    }

    @Test
    fun anythingElseIsNothing() {
        assertNull(Today.parse("""{"v":2,"kind":"today","picks":[]}"""))
        assertNull(Today.parse("""{"v":1,"kind":"signed-out"}"""))
        assertEquals(true, Bridge.wantsServer("""{"v":1,"kind":"server"}"""))
        assertEquals(false, Bridge.wantsServer("""{"v":1,"kind":"signed-out"}"""))
        assertNull(Today.parse("not json"))
        assertNull(Today.parse("""{"v":1,"kind":"today","picks":[{"title":"no id"}]}"""))
        assertEquals("signed-out", Today.kind("""{"v":1,"kind":"signed-out"}"""))
        assertNull(Today.kind("""{"kind":"today"}"""))
        assertNull(Today.kind("[]"))
    }
}
