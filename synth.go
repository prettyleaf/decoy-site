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

// baseRPS is this mirror's typical requests per second at the daily peak.
func (s *Synth) baseRPS() float64 { return 420 + float64(s.h(1)%480) }

// load is the relative traffic level at t: CI fleets wake up with the
// working day, so it is low at 02Z, peaks around 13Z and drops at weekends.
func (s *Synth) load(t time.Time) float64 {
	h := float64(t.Hour()) + float64(t.Minute())/60
	day := 0.22 + 0.78*(0.5-0.5*math.Cos(2*math.Pi*(h-1.5)/24))
	switch t.Weekday() {
	case time.Saturday:
		day *= 0.45
	case time.Sunday:
		day *= 0.41
	}
	return day
}

// RPS is requests per second served during the second that contains t.
func (s *Synth) RPS(t time.Time) int {
	t = t.UTC()
	sec := uint64(t.Unix())
	noise := (s.unit(2, sec) - 0.5) * 0.16   // ±8 % per second
	wave := (s.unit(3, sec/60) - 0.5) * 0.12 // ±6 % per minute
	return int(s.baseRPS() * s.load(t) * (1 + noise + wave))
}

// EgressMbps is outbound traffic in megabits per second. Most requests are
// metadata; tarballs, wheels and image layers carry the bytes.
func (s *Synth) EgressMbps(t time.Time) float64 {
	t = t.UTC()
	perReq := 0.9 + 0.5*s.unit(9, uint64(t.Unix())/30) // Mbit per request-second
	return float64(s.RPS(t)) * perReq
}

// HitRate is the share of requests answered from the regional cache, in
// percent.
func (s *Synth) HitRate(t time.Time) float64 {
	t = t.UTC()
	return 96.2 + 2.6*s.unit(4, uint64(t.Unix())/120) - 1.2*s.load(t)*s.unit(5, uint64(t.Unix())/600)
}

// TTFB is the median time to first byte for a cache hit, in milliseconds.
func (s *Synth) TTFB(t time.Time) int {
	return 7 + int(s.load(t)*5) + int(s.h(6, uint64(t.Unix())/20)%4)
}

// Objects is the number of artifacts stored for an ecosystem at t: it grows
// by a steady amount a day and never shrinks.
func (s *Synth) Objects(eco int, t time.Time) int64 {
	base := []int64{1_180_000, 362_000, 91_000, 38_500}[eco]
	growth := []int64{2_300, 640, 190, 85}[eco]
	days := t.UTC().Sub(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)).Hours() / 24
	jitter := int64(s.h(30, uint64(eco)) % 40_000)
	return base + jitter + int64(days*float64(growth))
}

// LastSync is when an ecosystem's upstream index was last checked: every
// few minutes, so always a little in the past.
func (s *Synth) LastSync(eco int, t time.Time) time.Time {
	t = t.UTC()
	period := []int64{60, 120, 90, 300}[eco]
	slot := t.Unix() / period * period
	lag := int64(s.h(31, uint64(eco), uint64(slot)) % 25)
	return time.Unix(slot+lag-period, 0).UTC()
}

type HourRow struct {
	Hour     time.Time
	Requests int64
	EgressGB float64
	HitRate  float64
	TTFB     int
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
		k := 0.97 + 0.06*s.unit(7, uint64(start.Unix()))
		rows = append(rows, HourRow{
			Hour:     start,
			Requests: int64(float64(s.RPS(mid)) * secs * k),
			EgressGB: s.EgressMbps(mid) * secs * k / 8 / 1000,
			HitRate:  s.HitRate(mid),
			TTFB:     s.TTFB(mid),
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
	{"npm", "npm registry"},
	{"pypi", "PyPI index"},
	{"go", "Go module proxy"},
	{"oci", "Container registry"},
	{"web", "Dashboard and API"},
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
	component     string
	title         string
	investigating string
	cause         string
	monitoring    string
	fix           string
}

var incidentKinds = []incidentKind{
	{"pypi", "Wheels for one release quarantined after a checksum change",
		"pip installs of a handful of packages are failing with a hash mismatch. Lockfiles that pin hashes are affected; unpinned installs fall back to older versions.",
		"An upstream maintainer deleted and re-uploaded wheels under the same file names. Our copies kept the original hashes, PyPI now lists new ones, and the mirror refused to serve either until a person looked.",
		"We confirmed with the project's release notes that the re-upload was intentional and published both hashes in the index, marking the old files as yanked.",
		"Installs work again. If your lockfile pins the old hash it still resolves; regenerate it at your convenience to pick up the new files."},
	{"oci", "Pulls of arm64 images returning the amd64 variant",
		"Some arm64 hosts pulling multi-arch images through the mirror received amd64 layers and failed to start containers with exec format error.",
		"A cache key for image indexes left out the platform when the client sent a single Accept type, so one platform's manifest was served for both.",
		"Platform is part of the key again and affected manifests were evicted. Re-pull the image on arm64 hosts that started failing in the last few hours.",
		"Resolved. We added a check that compares the served manifest's platform with the requested one before answering."},
	{"web", "Access token emails arriving up to two hours late",
		"Expiry reminders and new-member invitations are delayed. Package installs and the API are not affected.",
		"Our outbound mail provider throttled us after a burst of invitation emails from one large organisation joining at once.",
		"The queue is draining at the provider's normal rate. Invitations sent in the last two hours will arrive in order.",
		"All queued email is delivered. Invitations now go out in batches so a single organisation cannot fill the queue."},
	{"go", "go get failing for modules with uppercase letters in the path",
		"Fetching some modules whose import paths contain capital letters returns 404 from the mirror.",
		"A routing change normalised request paths to lower case before the proxy decoded the module path escaping (!x for X), so escaped paths no longer matched.",
		"The normalisation is removed for /go/ paths and the affected module versions resolve again.",
		"Resolved. Builds that cached the 404 may need go clean -modcache once."},
	{"npm", "Installs stalling on packages with very large metadata",
		"npm and pnpm installs that include a few packages with thousands of published versions are hanging for minutes before continuing.",
		"Full metadata documents over 40 MB were being re-fetched from upstream on every request because they exceeded a cache size limit set years ago.",
		"The size limit is raised and those documents are cached again. Clients that request abbreviated metadata were never affected.",
		"Install times are back to normal. We added an alert for metadata documents that skip the cache."},
	{"oci", "Docker Hub rate limits slowing first pulls",
		"First pulls of images not yet in the mirror are slow to start; cached images pull at normal speed.",
		"A spike of cold pulls from CI fleets after a popular base image release used up our upstream pull allowance for the hour.",
		"Pulls are spread across additional upstream credentials and the backlog of manifest refreshes is clearing.",
		"Resolved. The new base image tags are cached in CHANGEME_CITY, and our upstream allowance is raised for release days."},
	{"web", "Dashboard showing empty audit log for the last day",
		"The audit log page shows no fetches since yesterday. Fetches are still being recorded; only the dashboard view is affected.",
		"A query planner change after a database upgrade chose a full scan for the newest partition and timed out, which the page shows as an empty result.",
		"We pinned the index for that query. The page loads again and the missing day is visible.",
		"Resolved. No audit records were lost, and the daily exports to customer buckets ran as usual."},
	{"pypi", "Index listing missing files for new releases",
		"For some releases published in the last hour, the mirror's simple index lists only the source distribution, not the wheels.",
		"Wheels uploaded a few minutes after a release's first file were missed by our change feed, which treated the release as already synced.",
		"We re-synced every release from the last 24 hours. The missing wheels are listed and downloadable.",
		"Resolved. Sync now re-checks a release for late uploads for six hours after it first appears."},
	{"npm", "Elevated latency for scoped packages",
		"Requests for scoped packages (@scope/name) are taking several seconds. Unscoped packages are unaffected.",
		"An encoding change on one load balancer in CHANGEME_CITY sent %2f-encoded scoped names through a slow fallback path.",
		"The load balancer configuration is rolled back and latency for scoped packages is dropping.",
		"Latency is back to normal for all packages. The faulty configuration is blocked from being deployed again."},
	{"go", "Checksum database lookups timing out",
		"go commands are reporting timeouts verifying new modules against the checksum database through the mirror.",
		"Our connection pool to the upstream checksum database was exhausted after a release of a widely used module made many clients verify at once.",
		"The pool is enlarged and requests are flowing again. Retried go commands succeed.",
		"Resolved. Module downloads were never served unverified during the incident; affected builds failed rather than skipped the check."},
}

const historyDays = 90

// incidentFor returns the incident that started on the given UTC day, if any.
func (s *Synth) incidentFor(day time.Time) (Incident, bool) {
	d := uint64(day.Unix() / 86400)
	if s.h(20, d)%17 != 0 {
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
		{start.Add(mon), "Monitoring", k.monitoring},
		{start.Add(ident), "Identified", k.cause},
		{start, "Investigating", k.investigating},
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
		if s.h(20, e)%17 == 0 {
			count++
		}
	}
	return int((count + s.h(21)%n) % n)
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
