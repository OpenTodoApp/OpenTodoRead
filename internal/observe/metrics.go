// Package observe says how the server is doing, to whoever runs it: counters and timings in the text format Prometheus
// reads, what each background job did last, and, when the owner names a collector, traces over OTLP. It is written by
// hand rather than with the Prometheus and OpenTelemetry libraries, which bring dozens of packages for the little
// Read needs. Nothing leaves the server unless the owner asks for it, and no metric or span names an article, a source,
// a search or a person.
package observe

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Registry holds the metrics of a server.
type Registry struct {
	mu       sync.Mutex
	families []*Vec
	gauges   []func(*Page)
}

// Kinds of metric, as Prometheus names them.
const (
	counter   = "counter"
	histogram = "histogram"
)

// Vec is one metric, a series for each combination of its labels. A nil Vec counts nothing.
type Vec struct {
	name, help, kind string
	labels           []string
	buckets          []float64
	mu               sync.Mutex
	series           map[string]*series
}

type series struct {
	values []string
	sum    float64
	count  uint64
	// counts are per bucket, not cumulative; the last one is of what is over every bucket.
	counts []uint64
}

// seconds are the buckets of every duration: from what a cached answer takes to what a slow feed or a model does.
var seconds = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60}

// Counter adds a metric that only goes up. Its name ends in _total.
func (r *Registry) Counter(name, help string, labels ...string) *Vec {
	return r.add(&Vec{name: name, help: help, kind: counter, labels: labels})
}

// Seconds adds a metric of durations. Its name ends in _seconds.
func (r *Registry) Seconds(name, help string, labels ...string) *Vec {
	return r.add(&Vec{name: name, help: help, kind: histogram, labels: labels, buckets: seconds})
}

func (r *Registry) add(v *Vec) *Vec {
	v.series = map[string]*series{}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.families = append(r.families, v)
	return v
}

// Gauges adds a function that writes, at each reading, what is measured then: sizes, counts, ages.
func (r *Registry) Gauges(write func(*Page)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gauges = append(r.gauges, write)
}

func (v *Vec) at(values []string) *series {
	if len(values) != len(v.labels) {
		panic("observe: " + v.name + " wants the labels " + strings.Join(v.labels, ", "))
	}
	key := strings.Join(values, "\xff")
	s := v.series[key]
	if s == nil {
		s = &series{values: slices.Clone(values), counts: make([]uint64, len(v.buckets)+1)}
		v.series[key] = s
	}
	return s
}

// Add adds n to the counter with these label values.
func (v *Vec) Add(n float64, values ...string) {
	if v == nil {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.at(values).sum += n
}

// Observe records one duration.
func (v *Vec) Observe(d time.Duration, values ...string) {
	if v == nil {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	s, x := v.at(values), d.Seconds()
	s.sum += x
	s.count++
	s.counts[sort.SearchFloat64s(v.buckets, x)]++
}

// Totals are, for the series that match keeps, how many were recorded and their sum; for a counter only the sum.
func (v *Vec) Totals(match func(values []string) bool) (count uint64, sum float64) {
	if v == nil {
		return 0, 0
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	for _, s := range v.series {
		if match == nil || match(s.values) {
			count += s.count
			sum += s.sum
		}
	}
	return count, sum
}

// Quantile estimates the duration under which the share q of what was recorded fell, as histogram_quantile does.
func (v *Vec) Quantile(q float64, match func(values []string) bool) time.Duration {
	if v == nil {
		return 0
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	counts, total := make([]uint64, len(v.buckets)+1), uint64(0)
	for _, s := range v.series {
		if match == nil || match(s.values) {
			for i, n := range s.counts {
				counts[i] += n
			}
			total += s.count
		}
	}
	if total == 0 {
		return 0
	}
	rank, below := q*float64(total), 0.0
	for i, n := range counts {
		if below+float64(n) >= rank && n > 0 {
			if i == len(v.buckets) {
				break
			}
			low := 0.0
			if i > 0 {
				low = v.buckets[i-1]
			}
			return time.Duration((low + (v.buckets[i]-low)*(rank-below)/float64(n)) * float64(time.Second))
		}
		below += float64(n)
	}
	return time.Duration(v.buckets[len(v.buckets)-1] * float64(time.Second))
}

// Page is a reading being written, in the text format 0.0.4.
type Page struct {
	w    *bufio.Writer
	said map[string]bool
}

// Gauge writes one value measured now. Labels are pairs of name and value; the series of one name follow each other.
func (p *Page) Gauge(name, help string, value float64, labels ...string) {
	p.value(name, help, "gauge", value, labels)
}

// Total writes a counter that something else keeps.
func (p *Page) Total(name, help string, value float64, labels ...string) {
	p.value(name, help, counter, value, labels)
}

func (p *Page) value(name, help, kind string, value float64, pairs []string) {
	p.head(name, help, kind)
	var names, values []string
	for i := 0; i+1 < len(pairs); i += 2 {
		names, values = append(names, pairs[i]), append(values, pairs[i+1])
	}
	p.line(name, names, values, "", value)
}

func (p *Page) head(name, help, kind string) {
	if !p.said[name] {
		p.said[name] = true
		_, _ = fmt.Fprintf(p.w, "# HELP %s %s\n# TYPE %s %s\n", name, help, name, kind)
	}
}

var escape = strings.NewReplacer(`\`, `\\`, "\n", `\n`, `"`, `\"`)

func (p *Page) line(name string, labels, values []string, le string, value float64) {
	_, _ = p.w.WriteString(name)
	if len(labels) > 0 || le != "" {
		var in []string
		for i, l := range labels {
			in = append(in, l+`="`+escape.Replace(values[i])+`"`)
		}
		if le != "" {
			in = append(in, `le="`+le+`"`)
		}
		_, _ = p.w.WriteString("{" + strings.Join(in, ",") + "}")
	}
	_, _ = p.w.WriteString(" " + number(value) + "\n")
}

func number(v float64) string {
	if math.IsInf(v, 1) {
		return "+Inf"
	}
	return strconv.FormatFloat(v, 'g', -1, 64)
}

// Write writes every metric, always in the same order.
func (r *Registry) Write(w io.Writer) error {
	r.mu.Lock()
	families, gauges := slices.Clone(r.families), slices.Clone(r.gauges)
	r.mu.Unlock()
	p := &Page{w: bufio.NewWriter(w), said: map[string]bool{}}
	for _, v := range families {
		v.write(p)
	}
	for _, g := range gauges {
		g(p)
	}
	return p.w.Flush()
}

func (v *Vec) write(p *Page) {
	v.mu.Lock()
	defer v.mu.Unlock()
	p.head(v.name, v.help, v.kind)
	keys := make([]string, 0, len(v.series))
	for k := range v.series {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		s := v.series[k]
		if v.kind == counter {
			p.line(v.name, v.labels, s.values, "", s.sum)
			continue
		}
		n := uint64(0)
		for i, le := range v.buckets {
			n += s.counts[i]
			p.line(v.name+"_bucket", v.labels, s.values, number(le), float64(n))
		}
		p.line(v.name+"_bucket", v.labels, s.values, "+Inf", float64(s.count))
		p.line(v.name+"_sum", v.labels, s.values, "", s.sum)
		p.line(v.name+"_count", v.labels, s.values, "", float64(s.count))
	}
}
