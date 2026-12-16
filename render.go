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
		"seg7":    func(v any, cells int) template.HTML { return segHTML("7", fmt.Sprint(v), cells) },
		"seg14":   func(v any, cells int) template.HTML { return segHTML("14", fmt.Sprint(v), cells) },
		"num":     groupDigits,
		"mega":    func(v int64) string { return fmt.Sprintf("%.2f", float64(v)/1e6) },
		"kilo":    func(v int64) string { return fmt.Sprintf("%.1f", float64(v)/1e3) },
		"pct":     func(v float64, prec int) string { return fmt.Sprintf("%.*f", prec, v) },
		"date":    func(t time.Time) string { return t.UTC().Format("2 Jan 2006") },
		"isodate": func(t time.Time) string { return t.UTC().Format("2006-01-02") },
		"iso":     func(t time.Time) string { return t.UTC().Format(time.RFC3339) },
		"hhmm":    func(t time.Time) string { return t.UTC().Format("15:04") },
		"hourz":   func(t time.Time) string { return t.UTC().Format("15") + "Z" },
		"dur":     humanDuration,
		"current": func(d *PageData, prefix string) bool {
			if prefix == "/" {
				return d.Path == "/"
			}
			return strings.HasPrefix(d.Path, prefix)
		},
	}
}

// segHTML renders a value in a segment face over its unlit ghost cells.
// The visual layers are hidden from assistive technology; the value itself is
// given once as plain text.
func segHTML(face, v string, cells int) template.HTML {
	all := "8"
	if face == "14" {
		all = "~"
	}
	v = strings.ToUpper(v)
	var lit, ghost strings.Builder
	n := 0
	for _, r := range v {
		if r != '.' && r != ':' {
			n++
		}
	}
	for ; n < cells; n++ {
		lit.WriteByte('!')
		ghost.WriteString(all)
	}
	for _, r := range v {
		switch r {
		case '.', ':':
			lit.WriteRune(r)
			ghost.WriteRune(r)
		case ' ':
			lit.WriteByte('!')
			ghost.WriteString(all)
		default:
			lit.WriteRune(r)
			ghost.WriteString(all)
		}
	}
	esc := template.HTMLEscapeString
	return template.HTML(fmt.Sprintf(
		`<span class="seg seg--%s"><span class="seg__ghost" aria-hidden="true">%s</span><span class="seg__lit" aria-hidden="true">%s</span><span class="vh">%s</span></span>`,
		face, esc(ghost.String()), esc(lit.String()), esc(strings.TrimSpace(v))))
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

type EdgeSnapshot struct {
	EPS      int
	P50      int
	P99      int
	Rejected float64
}

func (d *PageData) Edge() EdgeSnapshot {
	t := d.Now
	return EdgeSnapshot{
		EPS:      d.synth.EPS(t),
		P50:      d.synth.AcceptP50(t),
		P99:      d.synth.AcceptP99(t),
		Rejected: d.synth.RejectedPct(t),
	}
}

func (d *PageData) Hours(n int) []HourRow { return d.synth.Hours(d.Now, n) }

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
