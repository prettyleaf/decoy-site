package main

import (
	"fmt"
	"math"
	"time"
)

// Synth produces the edge's counters and status history. Everything is a
// pure function of the seed and the clock, so every request, every restart
// and every process agree with each other.
type Synth struct {
	seed uint64
	cfg  *Config
}

func mix(x uint64) uint64 { // splitmix64 finalizer
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

func (s *Synth) h(parts ...uint64) uint64 {
	x := s.seed
	for _, p := range parts {
		x = mix(x ^ mix(p))
	}
	return x
}

// unit returns a deterministic float in [0,1).
func (s *Synth) unit(parts ...uint64) float64 {
	return float64(s.h(parts...)>>11) / float64(1<<53)
}

// baseEPS is this edge's typical events per second at the daily peak.
func (s *Synth) baseEPS() float64 { return 1100 + float64(s.h(1)%900) }

// load is the relative traffic level at t: low at 03Z, peak around 14Z,
// lighter on weekends.
func (s *Synth) load(t time.Time) float64 {
	h := float64(t.Hour()) + float64(t.Minute())/60
	day := 0.38 + 0.62*(0.5-0.5*math.Cos(2*math.Pi*(h-2.5)/24))
	switch t.Weekday() {
	case time.Saturday:
		day *= 0.66
	case time.Sunday:
		day *= 0.61
	}
	return day
}

// EPS is events per second accepted during the second that contains t.
func (s *Synth) EPS(t time.Time) int {
	t = t.UTC()
	sec := uint64(t.Unix())
	noise := (s.unit(2, sec) - 0.5) * 0.12   // ±6 % per second
	wave := (s.unit(3, sec/60) - 0.5) * 0.10 // ±5 % per minute
	return int(s.baseEPS() * s.load(t) * (1 + noise + wave))
}

// AcceptP50 is the median time to accept a batch, in milliseconds.
func (s *Synth) AcceptP50(t time.Time) int {
	return 8 + int(s.load(t)*3) + int(s.h(4, uint64(t.Unix())/20)%3)
}

// AcceptP99 is the 99th percentile, in milliseconds.
func (s *Synth) AcceptP99(t time.Time) int {
	return 31 + int(s.load(t)*14) + int(s.h(5, uint64(t.Unix())/20)%9)
}

// RejectedPct is the share of events rejected (schema or size), in percent.
func (s *Synth) RejectedPct(t time.Time) float64 {
	return float64(s.h(6, uint64(t.Unix())/300)%4) / 100
}

type HourRow struct {
	Hour     time.Time
	Events   int64
	Batches  int64
	P50      int
	Rejected float64
	Current  bool
}

// Hours returns the last n hourly rows, oldest first; the last row is the
// current, partial hour.
func (s *Synth) Hours(now time.Time, n int) []HourRow {
	now = now.UTC()
	cur := now.Truncate(time.Hour)
	rows := make([]HourRow, 0, n)
	for i := n - 1; i >= 0; i-- {
		start := cur.Add(-time.Duration(i) * time.Hour)
		secs := 3600.0
		if i == 0 {
			secs = now.Sub(start).Seconds()
		}
		mid := start.Add(time.Duration(secs/2) * time.Second)
		ev := int64(float64(s.EPS(mid)) * secs * (0.97 + 0.06*s.unit(7, uint64(start.Unix()))))
		rows = append(rows, HourRow{
			Hour:     start,
			Events:   ev,
			Batches:  ev / int64(70+s.h(8, uint64(start.Unix()))%25),
			P50:      s.AcceptP50(mid),
			Rejected: s.RejectedPct(mid),
			Current:  i == 0,
		})
	}
	return rows
}

// ---------------------------------------------------------------------------
// Status history

type Component struct {
	ID   string
	Name string
}

var components = []Component{
	{"ingest", "Ingest API"},
	{"query", "Query API"},
	{"dashboard", "Dashboard"},
	{"edge", "Edge CHANGEME_REGION"},
}

type Incident struct {
	ID        string
	Title     string
	Component string
	Impact    string // "minor" or "major"
	Started   time.Time
	Resolved  time.Time
	Updates   []IncidentUpdate
}

type IncidentUpdate struct {
	At     time.Time
	Status string
	Body   string
}

func (i Incident) Duration() time.Duration { return i.Resolved.Sub(i.Started) }

type incidentKind struct {
	component string
	title     string
	cause     string
	fix       string
}

var incidentKinds = []incidentKind{
	{"ingest", "Elevated ingest latency", "A storage node in the region fell behind on compaction, so batches waited longer for acknowledgement. No events were dropped.", "Compaction caught up after we moved two partitions to healthy nodes. Accept times are back to normal."},
	{"query", "Delayed query results", "Queries over the last hour returned results up to several minutes behind real time while an index rebuild ran.", "The rebuild finished and query freshness recovered. Data received during the incident is fully searchable."},
	{"dashboard", "Dashboard sign-in errors", "Some sign-ins failed with an error page after a configuration change to session storage.", "We rolled the change back. Sessions created during the incident may need to sign in again."},
	{"ingest", "Increased 5xx rate on batch ingest", "A load balancer in the region returned 502 to a share of batch requests. Clients with retries enabled were unaffected.", "We replaced the faulty instance. Requests that received a 502 can be resent safely; batch ingest is idempotent per batch ID."},
	{"edge", "Network degradation at the CHANGEME_CITY edge", "An upstream transit provider dropped packets on one path, causing timeouts for some clients.", "Traffic was moved off the affected path. Our provider has since repaired the link."},
	{"query", "Saved searches not refreshing", "Scheduled saved searches skipped runs because of a stuck worker queue.", "We restarted the queue workers and re-ran the skipped schedules."},
}

const historyDays = 90

// incidentFor returns the incident that started on the given UTC day, if any.
func (s *Synth) incidentFor(day time.Time) (Incident, bool) {
	d := uint64(day.Unix() / 86400)
	if s.h(20, d)%37 != 0 {
		return Incident{}, false
	}
	k := incidentKinds[s.kindFor(d)]
	start := day.Add(time.Duration(s.h(22, d)%(20*60)) * time.Minute).Add(2 * time.Hour)
	dur := time.Duration(14+s.h(23, d)%85) * time.Minute
	impact := "minor"
	if s.h(24, d)%4 == 0 {
		impact = "major"
	}
	ident := time.Duration(4+s.h(25, d)%9) * time.Minute
	mon := dur - time.Duration(6+s.h(26, d)%10)*time.Minute
	if mon <= ident {
		mon = ident + 3*time.Minute
	}
	inc := Incident{
		ID:        fmt.Sprintf("%x", s.h(27, d)>>40),
		Title:     k.title,
		Component: k.component,
		Impact:    impact,
		Started:   start,
		Resolved:  start.Add(dur),
	}
	inc.Updates = []IncidentUpdate{
		{start.Add(dur), "Resolved", k.fix},
		{start.Add(mon), "Monitoring", "A fix is in place and we are watching the results."},
		{start.Add(ident), "Identified", k.cause},
		{start, "Investigating", "We are looking into reports of " + lowerFirst(k.title) + "."},
	}
	return inc, true
}

// kindFor picks the incident kind for day d. Kinds rotate in order through
// every incident day since the Unix epoch, so neighbouring incidents never
// share a kind and the same day always gets the same one.
func (s *Synth) kindFor(d uint64) int {
	n := uint64(len(incidentKinds))
	count := uint64(0)
	for e := uint64(0); e < d; e++ {
		if s.h(20, e)%37 == 0 {
			count++
		}
	}
	return int((count + s.h(21)%n) % n)
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	b := []byte(s)
	if b[0] >= 'A' && b[0] <= 'Z' {
		b[0] += 'a' - 'A'
	}
	return string(b)
}

// Incidents returns finished incidents from the last 90 days, newest first.
// An incident that would still be running at now is left out: the page never
// shows an ongoing problem.
func (s *Synth) Incidents(now time.Time) []Incident {
	now = now.UTC()
	today := now.Truncate(24 * time.Hour)
	var out []Incident
	for i := 0; i < historyDays; i++ {
		day := today.AddDate(0, 0, -i)
		if inc, ok := s.incidentFor(day); ok && inc.Resolved.Before(now) {
			out = append(out, inc)
		}
	}
	return out
}

type DayCell struct {
	Date    time.Time
	Level   string // "ok", "minor", "major"
	Minutes int
}

type ComponentStatus struct {
	Component
	Status string // always "operational" right now
	Uptime float64
	Days   []DayCell
}

func (s *Synth) Components(now time.Time) []ComponentStatus {
	now = now.UTC()
	incs := s.Incidents(now)
	today := now.Truncate(24 * time.Hour)
	out := make([]ComponentStatus, 0, len(components))
	for _, c := range components {
		cs := ComponentStatus{Component: c, Status: "operational"}
		var down float64
		for i := historyDays - 1; i >= 0; i-- {
			day := today.AddDate(0, 0, -i)
			cell := DayCell{Date: day, Level: "ok"}
			for _, inc := range incs {
				if inc.Component == c.ID && inc.Started.Truncate(24*time.Hour).Equal(day) {
					cell.Minutes += int(inc.Duration().Minutes())
					if inc.Impact == "major" || cell.Level == "major" {
						cell.Level = "major"
						down += inc.Duration().Minutes()
					} else {
						cell.Level = "minor"
						down += inc.Duration().Minutes() * 0.3
					}
				}
			}
			cs.Days = append(cs.Days, cell)
		}
		cs.Uptime = 100 * (1 - down/(historyDays*24*60))
		out = append(out, cs)
	}
	return out
}
