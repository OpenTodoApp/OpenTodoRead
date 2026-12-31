package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/ai"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The statistics (OpenSpec: statistics): what came in, what the person did with it, what stays, and what Read noticed
// in it. All of it is counted here, on the person's own server, from numbers kept by the hour (store.Note), and goes
// nowhere else. No search, question or title is among them.

func (s *Server) statsRoutes() {
	s.handle("GET /api/v1/stats", signedIn, s.stats)
	s.handle("PUT /api/v1/stats/prices", signedIn, s.setPrices)
}

const (
	pricesSetting = "ai_prices"
	// topMost is how many sources and subjects are named.
	topMost = 8
	// loudPerDay is how many articles a day make a source loud.
	loudPerDay = 10
	// longest is the furthest the statistics go back.
	longest = 10 * 366
)

var (
	errPeriod = &failure{http.StatusBadRequest, "period", "The period is 7, 30, 365 or all."}
	errZone   = &failure{http.StatusBadRequest, "timezone", "Name the time zone as in Europe/Rome."}
	errPrices = &failure{http.StatusBadRequest, "prices", "Give at most 50 models a price for a million tokens in and out, from 0 to 100000."}
)

// --- What is counted ---

// via is where a request comes from: the app, the command line, or another program. Agents over MCP are "mcp".
func (v *visitor) via(r *http.Request) string {
	switch {
	case !v.token:
		return "app"
	case strings.HasPrefix(r.UserAgent(), "otr/"):
		return "cli"
	}
	return "api"
}

// typing remembers the last words searched from each place, so that a search made as the person types counts once.
// It is only in memory.
type typing struct {
	mu   sync.Mutex
	last map[string]typed
}

type typed struct {
	words string
	at    time.Time
}

// goesOn says whether words are the last search of via going on, and remembers them.
func (t *typing) goesOn(via, words string, now time.Time) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.last == nil {
		t.last = map[string]typed{}
	}
	was := t.last[via]
	t.last[via] = typed{words, now}
	return was.words != "" && now.Sub(was.at) < 30*time.Second && (strings.HasPrefix(words, was.words) || strings.HasPrefix(was.words, words))
}

// noteSearch counts a search; a list without words is not one.
func (s *Server) noteSearch(ctx context.Context, words, via string) {
	words = strings.ToLower(strings.TrimSpace(words))
	if words != "" && !s.typing.goesOn(via, words, s.Now()) {
		s.note(ctx, store.ActSearch, via, 1, 0)
	}
}

// note adds to the statistics. What the person asked for is done by then: a number that cannot be written is only
// logged.
func (s *Server) note(ctx context.Context, kind, key string, n int, amount int64) {
	if err := s.Store.Note(context.WithoutCancel(ctx), s.Now(), kind, key, n, amount); err != nil {
		s.Log.Error("counting for the statistics", "kind", kind, "error", err)
	}
}

// usedModel counts a request to the AI model, in the metrics and in the statistics.
func (s *Server) usedModel(u ai.Use) {
	s.Observe.Model(u.Task, u.In, u.Out, u.Took, u.Err)
	if u.Err != nil && u.In == 0 && u.Out == 0 {
		return
	}
	key := u.Task + " " + u.Model
	s.note(context.Background(), store.ActModelIn, key, 1, u.In)
	s.note(context.Background(), store.ActModelOut, key, 1, u.Out)
}

// --- What is shown ---

type statsView struct {
	// Period is "7", "30", "365" or "all"; From and To are its first and last day in Timezone; Since is the first day
	// anything was counted, which may be later than From.
	Period   string `json:"period"`
	Timezone string `json:"timezone"`
	From     string `json:"from"`
	To       string `json:"to"`
	Since    string `json:"since,omitempty"`
	// Totals are of the period; Before of the one before it, as long, when the counting had begun by then.
	Totals statsTotals  `json:"totals"`
	Before *statsTotals `json:"before,omitempty"`
	Days   []statsDay   `json:"days"`
	// Week are the articles opened by day of the week, Monday first, and hour.
	Week     [7][24]int     `json:"week"`
	Five     statsFive      `json:"five"`
	Sources  statsSources   `json:"sources"`
	Memory   statsMemory    `json:"memory"`
	Asked    statsAsked     `json:"asked"`
	Mail     statsMail      `json:"mail"`
	OpenTodo statsOpenTodo  `json:"opentodo"`
	AI       statsAI        `json:"ai"`
	Server   statsServer    `json:"server"`
	Insights []statsInsight `json:"insights"`
}

type statsTotals struct {
	Arrived int `json:"arrived"`
	Opened  int `json:"opened"`
	Kept    int `json:"kept"`
	// Minutes is about how long what was opened takes to read.
	Minutes int `json:"minutes"`
}

type statsDay struct {
	Date string `json:"date"`
	statsTotals
	// Memory is how many things the memory held at the end of the day, of those still in it.
	Memory int `json:"memory"`
}

type statsFive struct {
	Chosen int `json:"chosen"`
	Opened int `json:"opened"`
	// Days are those in which at least one of the five was opened.
	Days int `json:"days"`
	More int `json:"more"`
	Less int `json:"less"`
}

type statsSource struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Arrived int    `json:"arrived"`
	Opened  int    `json:"opened"`
	Minutes int    `json:"minutes"`
}

type statsSources struct {
	All int `json:"all"`
	// Top are those opened most.
	Top []statsSource `json:"top"`
	// Broken, Quiet, Never and Loved are as in the sources' care, over the last 30 days; Loud write 10 articles a day or
	// more in the period.
	Broken int `json:"broken"`
	Quiet  int `json:"quiet"`
	Never  int `json:"never"`
	Loved  int `json:"loved"`
	Loud   int `json:"loud"`
}

type statsMemory struct {
	All      int             `json:"all"`
	Subjects []store.Subject `json:"subjects"`
	// Highlights and Notes are all there are; Fresh the highlights of the period; Echoes the new articles that follow
	// up something kept, in the period.
	Highlights int `json:"highlights"`
	Notes      int `json:"notes"`
	Fresh      int `json:"fresh"`
	Echoes     int `json:"echoes"`
}

// statsAsked are the searches, the questions to the articles and those to the memory, by where they came from.
type statsAsked struct {
	Searches  map[string]int `json:"searches"`
	Questions map[string]int `json:"questions"`
	Memory    map[string]int `json:"memory"`
	// Tools are the tools agents called over MCP, most called first.
	Tools []statsTool `json:"tools"`
	Calls int         `json:"calls"`
}

type statsTool struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type statsMail struct {
	Newsletters int `json:"newsletters"`
	Letters     int `json:"letters"`
}

type statsOpenTodo struct {
	Linked bool `json:"linked"`
	Sent   int  `json:"sent"`
	Done   int  `json:"done"`
}

type statsAI struct {
	Ready    bool            `json:"ready"`
	Requests int             `json:"requests"`
	In       int64           `json:"tokensIn"`
	Out      int64           `json:"tokensOut"`
	Tasks    []statsUse      `json:"tasks"`
	Models   []statsUse      `json:"models"`
	Prices   map[string]cost `json:"prices"`
	// Cost is what the models with a price cost, in the currency of the prices; absent when none has one.
	Cost *float64 `json:"cost,omitempty"`
}

type statsUse struct {
	Name     string   `json:"name"`
	Requests int      `json:"requests"`
	In       int64    `json:"tokensIn"`
	Out      int64    `json:"tokensOut"`
	Cost     *float64 `json:"cost,omitempty"`
}

// cost is the price the person wrote for a million tokens of a model.
type cost struct {
	In  float64 `json:"in"`
	Out float64 `json:"out"`
}

type statsServer struct {
	Bytes int64 `json:"bytes"`
	// Grew is how much the database grew since GrewSince, the first day of the period its size is known.
	Grew      int64  `json:"grew"`
	GrewSince string `json:"grewSince,omitempty"`
	Fetches   int    `json:"fetches"`
	Failed    int    `json:"failed"`
}

// statsInsight is something Read noticed, only by counting: no AI. Kind says what; the rest are its numbers.
type statsInsight struct {
	Kind string `json:"kind"`
	// N and Percent are what the insight says; Name and ID what it is about; From and Until are hours.
	N       int    `json:"n,omitempty"`
	Count   int    `json:"count,omitempty"`
	Percent int    `json:"percent,omitempty"`
	Name    string `json:"name,omitempty"`
	ID      string `json:"id,omitempty"`
	From    int    `json:"from,omitempty"`
	Until   int    `json:"until,omitempty"`
	// Text says it in English, for agents and the command line; the app says it in the person's language.
	Text string `json:"text"`
}

// span is a period in the person's days.
type span struct {
	name       string
	zone       *time.Location
	from, to   time.Time // from the first midnight to the one after the last day
	days       int
	statsSince time.Time
}

func dayOf(t time.Time, zone *time.Location) time.Time {
	y, m, d := t.In(zone).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, zone)
}

// zoneOf is the time zone a name such as Europe/Rome says; UTC without one.
func zoneOf(name string) (*time.Location, error) {
	if name == "" {
		return time.UTC, nil
	}
	zone, err := time.LoadLocation(name)
	if err != nil || len(name) > 60 || name == "Local" {
		return time.UTC, errZone
	}
	return zone, nil
}

func (s *Server) spanOf(ctx context.Context, period, zone string) (span, error) {
	at, err := zoneOf(zone)
	sp := span{name: period, zone: at}
	if err != nil {
		return sp, err
	}
	today := dayOf(s.Now(), sp.zone)
	first, err := s.Store.Count(ctx, today)
	if err != nil {
		return sp, err
	}
	if !first.First.IsZero() {
		sp.statsSince = dayOf(first.First, sp.zone)
	}
	switch period {
	case "7":
		sp.days = 7
	case "", "30":
		sp.name, sp.days = "30", 30
	case "365":
		sp.days = 365
	case "all":
		sp.days = 1
		if !sp.statsSince.IsZero() {
			sp.days = min(longest, 1+int(math.Round(today.Sub(sp.statsSince).Hours()/24)))
		}
	default:
		return sp, errPeriod
	}
	sp.from, sp.to = today.AddDate(0, 0, 1-sp.days), today.AddDate(0, 0, 1)
	return sp, nil
}

func (s *Server) statsOf(ctx context.Context, period, zone string) (*statsView, error) {
	sp, err := s.spanOf(ctx, period, zone)
	if err != nil {
		return nil, err
	}
	counted, err := s.Store.Count(ctx, sp.from)
	if err != nil {
		return nil, err
	}
	v := &statsView{Period: sp.name, Timezone: sp.zone.String(), From: sp.from.Format(time.DateOnly), To: sp.to.AddDate(0, 0, -1).Format(time.DateOnly)}
	if !sp.statsSince.IsZero() {
		v.Since = sp.statsSince.Format(time.DateOnly)
	}
	if err := s.statsDays(ctx, v, sp, counted); err != nil {
		return nil, err
	}
	keys, err := s.Store.ActivityByKey(ctx, sp.from, sp.to)
	if err != nil {
		return nil, err
	}
	v.Five.More, v.Five.Less = counted.More, counted.Less
	never, err := s.statsSources(ctx, v, sp, keys)
	if err != nil {
		return nil, err
	}
	v.Memory = statsMemory{All: len(counted.KeptAt), Highlights: counted.Marks, Notes: counted.Notes, Fresh: counted.FreshMarks, Echoes: counted.Echoes}
	subjects, err := s.Store.Subjects(ctx, sp.from)
	if err != nil {
		return nil, err
	}
	v.Memory.Subjects = subjects[:min(topMost, len(subjects))]
	v.statsAsked(keys)
	v.Mail = statsMail{counted.Newsletters, counted.Letters}
	if _, err := s.Store.OTDLink(ctx); err == nil {
		v.OpenTodo.Linked = true
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}
	v.OpenTodo.Sent, v.OpenTodo.Done = counted.Sent, counted.Done
	if err := s.statsAI(ctx, v, keys); err != nil {
		return nil, err
	}
	if err := s.statsServer(ctx, v, sp, keys); err != nil {
		return nil, err
	}
	v.Insights = insightsOf(v, subjects, never)
	return v, nil
}

// statsDays counts day by day, the hours of the week, and the period before.
func (s *Server) statsDays(ctx context.Context, v *statsView, sp span, counted store.Counted) error {
	hours, err := s.Store.ActivityByHour(ctx, sp.from, sp.to)
	if err != nil {
		return err
	}
	v.Days = make([]statsDay, sp.days)
	at := make(map[string]int, sp.days)
	for i := range v.Days {
		date := sp.from.AddDate(0, 0, i).Format(time.DateOnly)
		v.Days[i].Date, at[date] = date, i
	}
	fiveDays := map[int]bool{}
	for _, h := range hours {
		t := h.At().In(sp.zone)
		i, ok := at[t.Format(time.DateOnly)]
		if !ok {
			continue
		}
		n := int(h.N)
		switch h.Kind {
		case store.ActArrived:
			v.Days[i].Arrived += n
		case store.ActOpened:
			v.Days[i].Opened += n
			v.Days[i].Minutes += int(h.Amount)
			v.Week[(int(t.Weekday())+6)%7][t.Hour()] += n
		case store.ActChosen:
			v.Five.Chosen += n
		case store.ActChosenOpened:
			v.Five.Opened += n
			fiveDays[i] = true
		}
	}
	v.Five.Days = len(fiveDays)
	held := 0
	before := statsTotals{}
	start := sp.from.AddDate(0, 0, -sp.days)
	for _, t := range counted.KeptAt {
		switch {
		case !t.Before(sp.from):
			if i, ok := at[t.In(sp.zone).Format(time.DateOnly)]; ok {
				v.Days[i].Kept++
			}
			continue
		case !t.Before(start):
			before.Kept++
		}
		held++
	}
	for i := range v.Days {
		d := &v.Days[i]
		held += d.Kept
		d.Memory = held
		v.Totals.Arrived += d.Arrived
		v.Totals.Opened += d.Opened
		v.Totals.Kept += d.Kept
		v.Totals.Minutes += d.Minutes
	}
	if sp.name == "all" || sp.statsSince.IsZero() || sp.statsSince.After(start) {
		return nil
	}
	if hours, err = s.Store.ActivityByHour(ctx, start, sp.from); err != nil {
		return err
	}
	for _, h := range hours {
		switch h.Kind {
		case store.ActArrived:
			before.Arrived += int(h.N)
		case store.ActOpened:
			before.Opened += int(h.N)
			before.Minutes += int(h.Amount)
		}
	}
	v.Before = &before
	return nil
}

// statsSources counts by source, and says how many articles came in the period from sources never opened.
func (s *Server) statsSources(ctx context.Context, v *statsView, sp span, keys []store.Happened) (never int, err error) {
	list, sum, err := s.sourceList(ctx)
	if err != nil {
		return 0, err
	}
	by := make(map[string]*statsSource, len(list))
	all := make([]*statsSource, 0, len(list))
	for _, l := range list {
		row := &statsSource{ID: l.ID, Name: l.Name}
		by[l.ID] = row
		all = append(all, row)
	}
	for _, k := range keys {
		row := by[k.Key]
		if row == nil {
			continue
		}
		switch k.Kind {
		case store.ActArrived:
			row.Arrived = int(k.N)
		case store.ActOpened:
			row.Opened, row.Minutes = int(k.N), int(k.Amount)
		}
	}
	// The days there are numbers for, so that a source is not called quiet, or loud, by days nobody counted.
	days := float64(sp.days)
	if sp.statsSince.After(sp.from) {
		days = max(1, math.Round(sp.to.Sub(sp.statsSince).Hours()/24))
	}
	v.Sources = statsSources{All: sum.All, Top: []statsSource{}, Broken: sum.Groups[careBroken], Quiet: sum.Groups[careQuiet],
		Never: sum.Groups[careNever], Loved: sum.Groups[careLoved]}
	for i, l := range list {
		if l.Care == careNever {
			never += all[i].Arrived
		}
		if float64(all[i].Arrived) >= loudPerDay*days {
			v.Sources.Loud++
		}
	}
	sort.SliceStable(all, func(i, k int) bool { return all[i].Opened > all[k].Opened })
	for _, row := range all[:min(topMost, len(all))] {
		if row.Opened > 0 {
			v.Sources.Top = append(v.Sources.Top, *row)
		}
	}
	return never, nil
}

func (v *statsView) statsAsked(keys []store.Happened) {
	v.Asked = statsAsked{Searches: map[string]int{}, Questions: map[string]int{}, Memory: map[string]int{}, Tools: []statsTool{}}
	for _, k := range keys {
		switch k.Kind {
		case store.ActSearch:
			v.Asked.Searches[k.Key] = int(k.N)
		case store.ActAsk:
			v.Asked.Questions[k.Key] = int(k.N)
		case store.ActKnow:
			v.Asked.Memory[k.Key] = int(k.N)
		case store.ActTool:
			v.Asked.Calls += int(k.N)
			if len(v.Asked.Tools) < topMost {
				v.Asked.Tools = append(v.Asked.Tools, statsTool{k.Key, int(k.N)})
			}
		}
	}
}

func (s *Server) prices(ctx context.Context) (map[string]cost, error) {
	prices := map[string]cost{}
	raw, err := s.Store.Setting(ctx, pricesSetting)
	if errors.Is(err, store.ErrNotFound) {
		return prices, nil
	}
	if err != nil {
		return nil, err
	}
	return prices, json.Unmarshal(raw, &prices)
}

func (s *Server) statsAI(ctx context.Context, v *statsView, keys []store.Happened) (err error) {
	a := &v.AI
	if a.Prices, err = s.prices(ctx); err != nil {
		return err
	}
	if _, a.Ready, err = s.loadAI(ctx); err != nil {
		return err
	}
	tasks, models := map[string]*statsUse{}, map[string]*statsUse{}
	add := func(all map[string]*statsUse, name string, k store.Happened) {
		u := all[name]
		if u == nil {
			u = &statsUse{Name: name}
			all[name] = u
		}
		if k.Kind == store.ActModelIn {
			u.Requests += int(k.N)
			u.In += k.Amount
		} else {
			u.Out += k.Amount
		}
	}
	for _, k := range keys {
		if k.Kind != store.ActModelIn && k.Kind != store.ActModelOut {
			continue
		}
		task, model, _ := strings.Cut(k.Key, " ")
		add(tasks, task, k)
		add(models, model, k)
	}
	total := 0.0
	for name, u := range models {
		a.Requests, a.In, a.Out = a.Requests+u.Requests, a.In+u.In, a.Out+u.Out
		if p, ok := a.Prices[name]; ok {
			c := (float64(u.In)*p.In + float64(u.Out)*p.Out) / 1e6
			total += c
			u.Cost, a.Cost = &c, &total
		}
	}
	a.Tasks, a.Models = byTokens(tasks), byTokens(models)
	return nil
}

func byTokens(all map[string]*statsUse) []statsUse {
	list := make([]statsUse, 0, len(all))
	for _, u := range all {
		list = append(list, *u)
	}
	sort.Slice(list, func(i, k int) bool {
		a, b := list[i].In+list[i].Out, list[k].In+list[k].Out
		return a > b || a == b && list[i].Name < list[k].Name
	})
	return list
}

func (s *Server) statsServer(ctx context.Context, v *statsView, sp span, keys []store.Happened) error {
	m, err := s.Store.Measure(ctx, s.Now())
	if err != nil {
		return err
	}
	v.Server.Bytes = m.Bytes
	sizes, err := s.Store.Sizes(ctx, sp.from)
	if err != nil {
		return err
	}
	if len(sizes) > 0 {
		v.Server.Grew, v.Server.GrewSince = m.Bytes-sizes[0].N, sizes[0].At().In(sp.zone).Format(time.DateOnly)
	}
	for _, k := range keys {
		if k.Kind == store.ActFetch {
			v.Server.Fetches += int(k.N)
			if k.Key == "failed" {
				v.Server.Failed = int(k.N)
			}
		}
	}
	return nil
}

// --- What Read noticed ---

func percent(part, all int) int {
	if all <= 0 {
		return 0
	}
	return int(math.Round(100 * float64(part) / float64(all)))
}

// insightsOf says what is worth knowing in the numbers, what can be acted on first. Each asks for enough numbers to be
// true of more than a day or two.
func insightsOf(v *statsView, subjects []store.Subject, never int) []statsInsight {
	all := []statsInsight{}
	if v.Sources.Never >= 3 && never > 0 {
		share := percent(never, v.Totals.Arrived)
		all = append(all, statsInsight{Kind: "never", N: v.Sources.Never, Count: never, Percent: share,
			Text: fmt.Sprintf("%d sources are never opened. They brought %d articles, %d%% of everything.", v.Sources.Never, never, share)})
	}
	if v.Totals.Opened >= 10 {
		best, from := 0, 0
		var hours [24]int
		for _, day := range v.Week {
			for h, n := range day {
				hours[h] += n
			}
		}
		for h := range 23 {
			if n := hours[h] + hours[h+1]; n > best {
				best, from = n, h
			}
		}
		if share := percent(best, v.Totals.Opened); share >= 30 {
			all = append(all, statsInsight{Kind: "hours", From: from, Until: from + 2, Percent: share,
				Text: fmt.Sprintf("%d%% of what is opened is opened between %d:00 and %d:00.", share, from, from+2)})
		}
	}
	grown := store.Subject{}
	for _, t := range subjects {
		if t.Category != "" && t.Fresh > grown.Fresh {
			grown = t
		}
	}
	if grown.Fresh >= 3 {
		all = append(all, statsInsight{Kind: "subject", Name: grown.Category, N: grown.Fresh, Count: grown.Count,
			Text: fmt.Sprintf("%s grows most in the memory: %d kept in the period, %d in all.", grown.Category, grown.Fresh, grown.Count)})
	}
	if v.Sources.All >= 10 && v.Sources.Broken*10 >= v.Sources.All {
		all = append(all, statsInsight{Kind: "broken", N: v.Sources.Broken, Count: v.Sources.All,
			Text: fmt.Sprintf("%d of %d sources do not answer.", v.Sources.Broken, v.Sources.All)})
	}
	if v.Five.Chosen >= 15 {
		share := percent(v.Five.Opened, v.Five.Chosen)
		kind, text := "", ""
		switch {
		case share >= 60:
			kind, text = "five_good", "%d%% of the five are opened: they are chosen well."
		case share < 30:
			kind, text = "five_poor", "Only %d%% of the five are opened. Corrections and the weights of the signals change them."
		}
		if kind != "" {
			all = append(all, statsInsight{Kind: kind, Percent: share, N: v.Five.Opened, Count: v.Five.Chosen, Text: fmt.Sprintf(text, share)})
		}
	}
	if v.Totals.Opened >= 20 && v.Sources.All >= 10 {
		got, few := 0, 0
		for _, t := range v.Sources.Top {
			if got*2 >= v.Totals.Opened {
				break
			}
			got += t.Opened
			few++
		}
		if got*2 >= v.Totals.Opened && few <= 5 {
			all = append(all, statsInsight{Kind: "few", N: few, Count: v.Sources.All, Percent: percent(got, v.Totals.Opened),
				Text: fmt.Sprintf("%d sources of %d make %d%% of what is opened.", few, v.Sources.All, percent(got, v.Totals.Opened))})
		}
	}
	if v.Before != nil && v.Before.Opened >= 10 {
		change := percent(v.Totals.Opened-v.Before.Opened, v.Before.Opened)
		kind, word := "more", "more"
		if change < 0 {
			kind, word = "fewer", "fewer"
		}
		if change >= 25 || change <= -25 {
			n := max(change, -change)
			all = append(all, statsInsight{Kind: kind, Percent: n, N: v.Totals.Opened, Count: v.Before.Opened,
				Text: fmt.Sprintf("%d%% %s articles opened than in the period before.", n, word)})
		}
	}
	return all
}

func (s *Server) stats(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	v, err := s.statsOf(r.Context(), r.URL.Query().Get("period"), r.URL.Query().Get("timezone"))
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, v)
	return nil
}

// savePrices keeps what the person pays for a million tokens of each model, replacing what was there.
func (s *Server) savePrices(ctx context.Context, prices map[string]cost) (map[string]cost, error) {
	clean := map[string]cost{}
	for name, p := range prices {
		name = strings.TrimSpace(name)
		if name == "" || len(name) > 200 || !(p.In >= 0 && p.In <= 1e5) || !(p.Out >= 0 && p.Out <= 1e5) {
			return nil, errPrices
		}
		clean[name] = p
	}
	if len(clean) > 50 {
		return nil, errPrices
	}
	raw, err := json.Marshal(clean)
	if err != nil {
		return nil, err
	}
	return clean, s.Store.SetSetting(ctx, pricesSetting, raw)
}

func (s *Server) setPrices(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		Prices map[string]cost `json:"prices"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	prices, err := s.savePrices(r.Context(), in.Prices)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"prices": prices})
	return nil
}
