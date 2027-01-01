package tabletop

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

func note(id string, x, y int) store.Card {
	return store.Card{ID: id, Kind: store.CardNote, X: x, Y: y, Words: id}
}

func clear(t *testing.T, cards []store.Card) {
	t.Helper()
	for i := range cards {
		for j := range i {
			if (Sizes{}).Box(cards[i]).hits((Sizes{}).Box(cards[j]), 0) {
				t.Errorf("%s lies over %s", cards[i].ID, cards[j].ID)
			}
		}
	}
}

func TestNewCardsLieOverNothing(t *testing.T) {
	there := []store.Card{note("a", 0, 0), note("b", 300, 40)}
	fresh := []store.Card{}
	for i := range 11 {
		fresh = append(fresh, note(fmt.Sprint(i), 0, 0))
	}
	(Sizes{}).Lay(fresh, there, nil)
	if fresh[0].Y < 40 {
		t.Errorf("many cards not below what is there: %v", fresh[0])
	}
	clear(t, append(fresh, there...))
	(Sizes{}).Lay(fresh, there, &Point{X: 10, Y: 10})
	if fresh[0].X != 10 {
		t.Errorf("not where they were asked: %v", fresh[0])
	}
	clear(t, append(fresh, there...))
}

func TestCardsLaidOneByOneMakeRows(t *testing.T) {
	cards := []store.Card{}
	for i := range 7 {
		one := []store.Card{note(fmt.Sprint(i), 0, 0)}
		(Sizes{}).Lay(one, cards, nil)
		cards = append(cards, one...)
	}
	clear(t, cards)
	if cards[1].Y != 0 || cards[1].X < noteWide || cards[3].Y == 0 {
		t.Errorf("no rows: %v", cards)
	}
	if n := len((Sizes{}).Groups(cards, nil)); n != 7 {
		t.Errorf("%d groups of cards laid one by one", n)
	}
}

func TestGroupsAreWhatLiesCloseOrIsLinked(t *testing.T) {
	cards := []store.Card{
		note("far", 3000, 0), note("right", 250, 10), note("left", 0, 20), note("tied", 0, 2000),
		{ID: "title", Kind: store.CardHeading, X: 3000, Y: -140, Words: "Far"},
	}
	var got [][]string
	for _, g := range (Sizes{}).Groups(cards, []store.TableLink{{From: "left", To: "tied"}}) {
		var ids []string
		for _, i := range g {
			ids = append(ids, cards[i].ID)
		}
		got = append(got, ids)
	}
	if want := [][]string{{"title", "far"}, {"left", "right", "tied"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("%v, not %v", got, want)
	}
}

func TestSpreadKeepsGroupsApart(t *testing.T) {
	cards := make([]store.Card, 20)
	groups := make([][]*store.Card, 4)
	for i := range cards {
		cards[i] = note(fmt.Sprint(i), 0, 0)
		if i%5 == 0 {
			cards[i].Kind = store.CardHeading
		}
		groups[i/5] = append(groups[i/5], &cards[i])
	}
	(Sizes{}).Spread(groups, Point{-50, 70})
	clear(t, cards)
	if cards[0].X != -50 || cards[0].Y != 70 {
		t.Errorf("begins at %d %d", cards[0].X, cards[0].Y)
	}
	if got := (Sizes{}).Groups(cards, nil); len(got) != 4 || len(got[0]) != 5 {
		t.Errorf("read as %v", got)
	}
}

func TestGather(t *testing.T) {
	sea, war, food := []float32{1, 0, 0}, []float32{0, 1, 0}, []float32{0, 0, 1}
	bySeed, others := Gather([][]float32{sea, war, food, nil, sea, food, war}, [][]float32{sea}, 0.5)
	if !reflect.DeepEqual(bySeed, [][]int{{0, 4}}) {
		t.Errorf("under the heading: %v", bySeed)
	}
	if len(others) != 3 || !reflect.DeepEqual(others[2], []int{3}) {
		t.Errorf("the others: %v", others)
	}
	if _, all := Gather([][]float32{sea}, nil, 0); len(all) != 1 {
		t.Errorf("one alone: %v", all)
	}
}
