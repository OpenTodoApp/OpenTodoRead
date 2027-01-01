package names

import (
	"slices"
	"strings"
	"testing"
)

func TestOf(t *testing.T) {
	for _, c := range []struct {
		name, title, text string
		want              string // person P, org O, place L, in order
		not               string
	}{
		{"a role before a person", "", "On Monday Apple CEO Tim Cook spoke in California. Cook said that Apple is well.", "Tim Cook P, Apple O, California", "Monday, CEO, Cook"},
		{"whose", "", "We read Bloomberg’s Mark Gurman in the press, and Apple's Tim Cook.", "Bloomberg O, Mark Gurman P, Apple O, Tim Cook P", "Bloomberg Mark Gurman"},
		{"letters that are no first name", "", "She spoke at the TED Conference in May.", "TED Conference", ""},
		{"a short form", "", "We met Sam Altman yesterday. Altman was late, as Altman is.", "Sam Altman P", "Altman"},
		{"a short form that opens", "", "We met Sam Altman yesterday. Altman smiled.", "Sam Altman P", "Altman"},
		{"only the short form", "", "They say that Altman was late.", "Altman", ""},
		{"a first name alone", "", "We met Christina at the door.", "", "Christina"},
		{"a first name of a whole one", "", "We met Christina Koch at the door, and then Christina left.", "Christina Koch P", "Christina"},
		{"the start of a sentence", "", "Bread is good. Yesterday it was better. However, Google makes none.", "Google O", "Bread, Yesterday, However"},
		{"a headline", "Why Nobody Wants The New Phone", "The new phone by Nokia is heavy.", "Nokia", "Why Nobody Wants, Phone"},
		{"a name of a headline", "Nokia Makes Another Very Heavy Phone", "The phone by Nokia is heavy.", "Nokia", "Phone"},
		{"institutions", "", "She left the University of Oxford for the Bank of England in Europe.", "University of Oxford O, Bank of England O, Europe L", "Oxford, Bank"},
		{"places that open like a sentence", "", "New York is large. Los Angeles too. In New Zealand it rains.", "New York L, Los Angeles L, New Zealand L", "York, Angeles"},
		{"us and US", "", "He told us that the US will wait. The U.S. said so too.", "US L", ""},
		{"compounds", "", "An AI-powered phone and a China-backed firm. I’m sure it’s fine.", "China L", "AI-powered, China-backed, I’m"},
		{"particles", "", "So spoke Ursula von der Leyen, and then Leonardo da Vinci.", "Ursula von der Leyen P, Leonardo da Vinci P", "Leyen"},
		{"initials", "", "The book by J. K. Rowling sold well in the town.", "J. K. Rowling", ""},
		{"Italian", "", "Ieri il presidente Sergio Mattarella ha parlato dell'Europa con la Banca d'Italia. Mattarella era a Milano.", "Sergio Mattarella P, Europa L, Banca d'Italia O, Milano L", "Ieri, Italia"},
		{"German", "", "Gestern hat die Kanzlerin Angela Merkel in der Stadt mit der Presse und dem Rat nicht über das Wetter gesprochen.", "Angela Merkel P", "Stadt, Presse, Rat, Wetter"},
		{"Russian cases", "", "Президент Владимир Путин прилетел. Потом Владимира Путина видели в Москве.", "Владимир Путин P, Москве L", "Потом"},
		{"Ukrainian", "", "Вчора президент Володимир Зеленський був в Україні.", "Володимир Зеленський P, Україні L", "Вчора"},
		{"no capitals", "", "昨日、東京で会議がありました。", "", ""},
		{"shouting", "", "JOIN OUR NEWSLETTER\nwe write of NASA and of OpenAI.", "NASA O, OpenAI O", "JOIN OUR NEWSLETTER"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var got []string
			for _, n := range Of(c.title, c.text, 20, nil) {
				s := n.Text
				switch {
				case n.Place:
					s += " L"
				case n.Person:
					s += " P"
				case n.Org:
					s += " O"
				}
				got = append(got, s)
			}
			for _, w := range strings.Split(c.want, ", ") {
				if w != "" && !slices.Contains(got, w) {
					t.Errorf("no %q in %q", w, got)
				}
			}
			for _, w := range strings.Split(c.not, ", ") {
				if w != "" && slices.ContainsFunc(got, func(g string) bool { return g == w || strings.HasPrefix(g, w+" ") && len(g) == len(w)+2 }) {
					t.Errorf("%q in %q", w, got)
				}
			}
		})
	}
}

func TestKnownNamesDecideADoubt(t *testing.T) {
	known := func(k string) bool { return k == "nvidia" }
	if got := Of("", "Nvidia grew. Bread fell.", 9, known); len(got) != 1 || got[0].Text != "Nvidia" {
		t.Fatalf("%v", got)
	}
	if got := Of("", "Nvidia grew.", 9, nil); len(got) != 0 {
		t.Fatalf("%v", got)
	}
	// A word the text also writes small is that word.
	if got := Of("", "Signal the driver. A signal is enough.", 9, func(string) bool { return true }); len(got) != 0 {
		t.Fatalf("%v", got)
	}
}

func TestKey(t *testing.T) {
	for _, same := range [][]string{
		{"Italy", "Italia", "Italien"}, {"Perché", "perche"}, {"OpenAI, Inc.", "OpenAI"}, {"The Verge", "Verge"},
		{"Россия", "России", "Россией", "Russia"}, {"Путин", "Путина", "Путину"}, {"Stati Uniti", "United States", "USA", "США"},
	} {
		for _, n := range same {
			if Key(n) != Key(same[0]) {
				t.Errorf("%q is %q, %q is %q", n, Key(n), same[0], Key(same[0]))
			}
		}
	}
	if Key("Georgia") == Key("Giorgia") || Key("Sam Altman") == Key("Altman") {
		t.Error("two names are one")
	}
}

func TestSaying(t *testing.T) {
	forms := Forms([]string{"sam altman"}, true)
	text := "A heading\nIt rained. Mr. Altman left at 5 p.m. with a bag. It rained again.\nThen Sam Altman, the chief executive of OpenAI, came back. He sat."
	got, intro := Saying(text, forms)
	if intro != Introduces || got != "Then Sam Altman, the chief executive of OpenAI, came back." {
		t.Fatalf("%q %v", got, intro)
	}
	got, intro = Saying("It rained. Mr. Altman left with a bag. It rained again.", forms)
	if intro != Names || got != "Mr. Altman left with a bag." {
		t.Fatalf("%q %v", got, intro)
	}
	for text, want := range map[string]int{
		"We met Altman. OpenAI CEO Sam Altman spoke of safety.": Opens, "So zeichnet zumindest doch der OpenAI-Chef Sam Altman seine Vision.": Mentions,
		"Here is Dr. Sam Altman at home.": Names,
	} {
		if got, intro := Saying(text, forms); intro != want || !strings.Contains(got, "Sam Altman") {
			t.Errorf("%q %d, not %d", got, intro, want)
		}
	}
	long := strings.Repeat("word ", 200) + "Altman " + strings.Repeat("word ", 200)
	if got, _ = Saying(long, forms); len(got) > 300 || !strings.Contains(got, "Altman") || !strings.HasPrefix(got, "…") || !strings.HasSuffix(got, "…") {
		t.Fatalf("%q", got)
	}
	if got, _ = Saying("Nobody is here at all today.", forms); got != "" {
		t.Fatalf("%q", got)
	}
	if !Says("as altman says, Altman is right", forms) || Says("altmanesque Altmanson", forms) {
		t.Fatal("Says")
	}
}

func FuzzOf(f *testing.F) {
	f.Add("A Title", "Text of J. K. Rowling’s l'Europa … U.S. «ПРИВЕТ» von der\n--")
	f.Fuzz(func(t *testing.T, title, text string) {
		for _, n := range Of(title, text, 10, func(string) bool { return true }) {
			if n.Key == "" || n.Text == "" || Key(n.Text) == "" {
				t.Fatalf("%+v", n)
			}
		}
		Saying(text, map[string]bool{"a": true, "europe": true})
	})
}

func TestShown(t *testing.T) {
	for in, want := range map[string]string{"України": "Україна", "Украине": "Украина", "Україна": "Україна", "США": "США", "Italia": "Italia", "Путина": "Путина"} {
		if got := Shown(in); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}
