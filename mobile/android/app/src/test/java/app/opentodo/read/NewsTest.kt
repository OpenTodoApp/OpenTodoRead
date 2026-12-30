package app.opentodo.read

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class NewsTest {
    @Test
    fun readsWhatIsNew() {
        val said = News.read(
            200,
            """{"on":true,"upTo":9,"news":[
                {"watcher":"w1","title":"SQLite","body":"Why (+2)","tag":"w1"},
                {"item":7,"title":"Il Post","body":"One","tag":"item-7"},
                {"source":"s1","title":"Il Post","body":"One (+4)","tag":"s1"}]}""",
        )
        assertEquals(
            News.Said(
                true, 9,
                listOf(
                    News.Notice("SQLite", "Why (+2)", "w1", "/?watcher=w1"),
                    News.Notice("Il Post", "One", "item-7", "/?item=7"),
                    News.Notice("Il Post", "One (+4)", "s1", "/?source=s1"),
                ),
            ),
            said,
        )
    }

    @Test
    fun afterDaysAwayShowsTheLast() {
        val news = (1..50).joinToString(",") { """{"item":$it,"title":"S","body":"T$it","tag":"item-$it"}""" }
        val said = News.read(200, """{"on":true,"upTo":50,"news":[$news]}""")!!
        assertEquals(News.MOST, said.news.size)
        assertEquals("T50", said.news.last().body)
    }

    @Test
    fun stopsWhenTheServerSaysSo() {
        assertEquals(false, News.read(200, """{"on":false,"upTo":0,"news":[]}""")!!.on)
        // Signed out there: the key opens nothing any more.
        assertEquals(false, News.read(401, null)!!.on)
    }

    @Test
    fun anythingElseIsForTheNextTime() {
        assertNull(News.read(404, null)) // an older server
        assertNull(News.read(502, null))
        assertNull(News.read(200, "<html>"))
        assertNull(News.read(200, """{"on":true,"upTo":1,"news":[{"title":"about nothing"}]}"""))
    }

    @Test
    fun readsWhatThePageAsks() {
        assertEquals(News.Want("on", ""), News.parse("""{"v":1,"kind":"notify","want":"on"}"""))
        assertEquals(News.Want("seen", "item-7"), News.parse("""{"v":1,"kind":"notify","want":"seen","tag":"item-7"}"""))
        assertNull(News.parse("""{"v":2,"kind":"notify","want":"on"}"""))
        assertNull(News.parse("""{"v":1,"kind":"today","picks":[]}"""))
        assertNull(News.parse("no"))
    }
}
