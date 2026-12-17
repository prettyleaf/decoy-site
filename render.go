package main

import (
	"fmt"
	"html/template"
	"math"
	"strings"
	"time"
)

func (s *Server) funcs() template.FuncMap {
	return template.FuncMap{
		"num":      groupDigits,
		"f1":       func(v float64) string { return fmt.Sprintf("%.1f", v) },
		"f2":       func(v float64) string { return fmt.Sprintf("%.2f", v) },
		"gbps":     func(mbps float64) string { return fmt.Sprintf("%.2f", mbps/1000) },
		"millions": func(v int64) string { return fmt.Sprintf("%.2f", float64(v)/1e6) },
		"date":     func(t time.Time) string { return t.UTC().Format("2 Jan 2006") },
		"isodate":  func(t time.Time) string { return t.UTC().Format("2006-01-02") },
		"iso":      func(t time.Time) string { return t.UTC().Format(time.RFC3339) },
		"hhmm":     func(t time.Time) string { return t.UTC().Format("15:04") },
		"hour":     func(t time.Time) string { return t.UTC().Format("15:04") },
		"ago":      agoText,
		"dur":      humanDuration,
		"current": func(d *PageData, prefix string) bool {
			if prefix == "/" {
				return d.Path == "/"
			}
			return strings.HasPrefix(d.Path, prefix)
		},
	}
}

// agoText says how long before now t was, the way a sync table does.
func agoText(now, t time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		m := int(d.Minutes())
		return fmt.Sprintf("%d %s ago", m, plural(m, "minute", "minutes"))
	default:
		h := int(d.Hours())
		return fmt.Sprintf("%d %s ago", h, plural(h, "hour", "hours"))
	}
}

func groupDigits(v any) string {
	var n int64
	switch x := v.(type) {
	case int:
		n = int64(x)
	case int64:
		n = x
	default:
		return fmt.Sprint(v)
	}
	s := fmt.Sprint(n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

func humanDuration(d time.Duration) string {
	m := int(math.Round(d.Minutes()))
	if m < 60 {
		return fmt.Sprintf("%d min", m)
	}
	if m%60 == 0 {
		return fmt.Sprintf("%d h", m/60)
	}
	return fmt.Sprintf("%d h %d min", m/60, m%60)
}

// ---------------------------------------------------------------------------
// Data the templates read

type RegionSnapshot struct {
	RPS     int
	Egress  float64 // Mbit/s
	HitRate float64
	TTFB    int
}

func (d *PageData) Region() RegionSnapshot {
	t := d.Now
	return RegionSnapshot{
		RPS:     d.synth.RPS(t),
		Egress:  d.synth.EgressMbps(t),
		HitRate: d.synth.HitRate(t),
		TTFB:    d.synth.TTFB(t),
	}
}

func (d *PageData) Hours(n int) []HourRow { return d.synth.Hours(d.Now, n) }

// Ecosystem is one upstream the mirror follows.
type Ecosystem struct {
	ID       string
	Name     string
	Path     string
	Upstream string
	Objects  int64
	LastSync time.Time
}

var ecosystems = []struct{ id, name, path, upstream string }{
	{"npm", "npm", "/npm/", "registry.npmjs.org"},
	{"pypi", "PyPI", "/pypi/simple/", "pypi.org"},
	{"go", "Go modules", "/go/", "proxy.golang.org"},
	{"oci", "Container images", "/v2/", "docker.io, ghcr.io, quay.io"},
}

func (d *PageData) Ecosystems() []Ecosystem {
	out := make([]Ecosystem, len(ecosystems))
	for i, e := range ecosystems {
		out[i] = Ecosystem{e.id, e.name, e.path, e.upstream, d.synth.Objects(i, d.Now), d.synth.LastSync(i, d.Now)}
	}
	return out
}

func (d *PageData) TotalObjects() int64 {
	var n int64
	for i := range ecosystems {
		n += d.synth.Objects(i, d.Now)
	}
	return n
}

func (d *PageData) Components() []ComponentStatus {
	cs := d.synth.Components(d.Now)
	for i := range cs {
		cs[i].Name = d.cfg.substitute(cs[i].Name)
	}
	return cs
}

func (d *PageData) Incidents() []Incident {
	incs := d.synth.Incidents(d.Now)
	for i := range incs {
		incs[i].Title = d.cfg.substitute(incs[i].Title)
		for j := range incs[i].Updates {
			incs[i].Updates[j].Body = d.cfg.substitute(incs[i].Updates[j].Body)
		}
	}
	return incs
}

func (d *PageData) ComponentName(id string) string {
	for _, c := range components {
		if c.ID == id {
			return d.cfg.substitute(c.Name)
		}
	}
	return id
}

func (d *PageData) Year() int { return d.Now.Year() }

func (d *PageData) Value(key string) string { return d.cfg.value(key) }

// FieldValue returns what the visitor typed into a form field, for
// re-rendering after a refusal.
func (d *PageData) FieldValue(name string) string {
	if d.Form == nil {
		return ""
	}
	return d.Form.Values[name]
}

func (d *PageData) FieldError(name string) string {
	if d.Form == nil {
		return ""
	}
	return d.Form.Errors[name]
}

func (d *PageData) StatusTitle() string {
	switch d.Status {
	case 404:
		return "Not found"
	case 405:
		return "Method not allowed"
	default:
		return "Error"
	}
}
