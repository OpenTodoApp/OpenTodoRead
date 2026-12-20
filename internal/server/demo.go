package server

// DemoSource is a source every demo visitor follows. Only these can be added on the demo, so that the demo server
// fetches no address a visitor chose.
type DemoSource struct{ URL, Title, SiteURL, Folder string }

// DemoSources are public feeds whose publishers expect readers to fetch them.
var DemoSources = []DemoSource{
	{"https://go.dev/blog/feed.atom", "The Go Blog", "https://go.dev/blog/", "Tech"},
	{"https://blog.rust-lang.org/feed.xml", "Rust Blog", "https://blog.rust-lang.org/", "Tech"},
	{"https://hnrss.org/frontpage", "Hacker News", "https://news.ycombinator.com/", "Tech"},
	{"https://www.sqlite.org/src/timeline.rss?y=ci&n=20", "SQLite", "https://www.sqlite.org/", "Tech"},
	{"https://www.nasa.gov/feed/", "NASA", "https://www.nasa.gov/", "Science"},
	{"https://www.quantamagazine.org/feed/", "Quanta Magazine", "https://www.quantamagazine.org/", "Science"},
	{"https://xkcd.com/atom.xml", "xkcd", "https://xkcd.com/", "Fun"},
	{"https://github.com/OpenTodoApp/OpenTodo/releases.atom", "OpenTodo releases", "https://github.com/OpenTodoApp/OpenTodo", "OpenTodo"},
}

func demoAllows(url string) bool {
	for _, d := range DemoSources {
		if d.URL == url {
			return true
		}
	}
	return false
}
