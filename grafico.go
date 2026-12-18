package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders the demo light curve on ruled notebook paper,
// deterministic byte-for-byte. Magnitude axis is inverted (brighter up).
func ChartSVG(s Summary) string {
	const W, H = 880, 460
	x0, x1, y0, y1 := 90.0, 820.0, 90.0, 390.0
	pad := 0.15
	lo, hi := s.Brightest-pad, s.Faintest+pad // lo = brighter (top)
	px := func(jd float64) float64 {
		if s.SpanDays == 0 {
			return x0
		}
		return x0 + (jd-s.FirstJD)/s.SpanDays*(x1-x0)
	}
	py := func(m float64) float64 { return y0 + (m-lo)/(hi-lo)*(y1-y0) }

	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 460" role="img" aria-label="Variable star light curve">` + "\n")
	b.WriteString(`<rect width="880" height="460" fill="#14100a"/>` + "\n")
	// ruled notebook lines + red margin
	for y := 70; y <= 430; y += 30 {
		b.WriteString(fmt.Sprintf(`<line x1="0" y1="%d" x2="880" y2="%d" stroke="#fde68a" stroke-opacity="0.13"/>`+"\n", y, y))
	}
	b.WriteString(`<line x1="64" y1="0" x2="64" y2="460" stroke="#f87171" stroke-opacity="0.45"/>` + "\n")
	b.WriteString(`<text x="84" y="48" font-family="monospace" font-size="23" font-weight="700" fill="#fef3c7">ARA 1472 — Light curve (magnitude, brighter up)</text>` + "\n")
	b.WriteString(fmt.Sprintf(`<text x="84" y="74" font-family="monospace" font-size="14" fill="#fde68a">%s · amplitude %.3f mag · period %.4f d (%s)</text>`+"\n",
		s.Star, s.Amplitude, s.PeriodUsed, s.PeriodSource))
	// magnitude gridlines
	for i := 0; i <= 4; i++ {
		m := lo + (hi-lo)*float64(i)/4
		y := py(m)
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#fde68a" stroke-opacity="0.25" stroke-dasharray="4 5"/><text x="70" y="%.1f" font-family="monospace" font-size="12" fill="#fde68a" text-anchor="end">%.2f</text>`+"\n",
			x0, y, x1, y, y+4, m))
	}
	// mean line
	b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#fbbf24" stroke-opacity="0.7" stroke-dasharray="8 4"/>`+"\n",
		x0, py(s.MeanMagnitude), x1, py(s.MeanMagnitude)))
	// curve + points
	var pts []string
	for _, o := range s.Observations {
		pts = append(pts, fmt.Sprintf("%.1f,%.1f", px(o.JD), py(o.Magnitude)))
	}
	b.WriteString(fmt.Sprintf(`<polyline points="%s" fill="none" stroke="#fde68a" stroke-width="2.5" stroke-opacity="0.85"/>`+"\n", strings.Join(pts, " ")))
	for _, o := range s.Observations {
		b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="3.6" fill="#fef3c7" stroke="#b45309" stroke-width="1.2"/>`+"\n", px(o.JD), py(o.Magnitude)))
	}
	b.WriteString(fmt.Sprintf(`<text x="%.1f" y="425" font-family="monospace" font-size="13" fill="#fde68a">JD %.1f</text><text x="%.1f" y="425" font-family="monospace" font-size="13" fill="#fde68a" text-anchor="end">JD %.1f</text>`+"\n",
		x0, s.FirstJD, x1, s.LastJD))
	b.WriteString("</svg>\n")
	return b.String()
}
