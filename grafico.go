package main

import (
	"fmt"
	"strings"
)

// graficoSVG renders the deterministic demo risk matrix as an SVG chart.
func graficoSVG() string {
	a, _ := Assess(demoScenario())
	colors := map[string]string{"green": "#2ee66b", "amber": "#ffb020", "red": "#ff3b30"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="880" height="460" viewBox="0 0 880 460">` + "\n")
	b.WriteString(`<rect width="880" height="460" rx="24" fill="#120b0d"/>` + "\n")
	b.WriteString(`<text x="40" y="52" font-family="sans-serif" font-size="26" font-weight="700" fill="#fff4ec">ARA 1018 — Urban Climate Guardian</text>` + "\n")
	fmt.Fprintf(&b, `<text x="40" y="82" font-family="sans-serif" font-size="15" fill="#ffb59d">Demo risk matrix · overall %.1f/100 · %s (%s)</text>`+"\n", a.Overall, a.Level, a.Nivel)
	y := 120
	for _, h := range a.Hazards {
		fmt.Fprintf(&b, `<circle cx="58" cy="%d" r="13" fill="%s"/>`+"\n", y+12, colors[h.Level])
		fmt.Fprintf(&b, `<text x="86" y="%d" font-family="sans-serif" font-size="17" fill="#fff4ec">%s</text>`+"\n", y+18, h.Label)
		b.WriteString(`<rect x="300" y="` + fmt.Sprint(y) + `" width="440" height="24" rx="12" fill="#2b1a1e"/>` + "\n")
		fmt.Fprintf(&b, `<rect x="300" y="%d" width="%.1f" height="24" rx="12" fill="%s"/>`+"\n", y, h.Score/100*440, colors[h.Level])
		fmt.Fprintf(&b, `<text x="756" y="%d" font-family="sans-serif" font-size="17" font-weight="700" fill="#fff4ec">%.1f</text>`+"\n", y+18, h.Score)
		y += 62
	}
	// threshold guides at 35 and 65
	for _, t := range []float64{35, 65} {
		x := 300 + t/100*440
		fmt.Fprintf(&b, `<line x1="%.1f" y1="112" x2="%.1f" y2="362" stroke="#ffffff" stroke-opacity="0.25" stroke-dasharray="4 4"/>`+"\n", x, x)
		fmt.Fprintf(&b, `<text x="%.1f" y="384" font-family="sans-serif" font-size="12" fill="#c9a89e">%.0f</text>`+"\n", x-8, t)
	}
	b.WriteString(`<text x="40" y="424" font-family="sans-serif" font-size="13" fill="#c9a89e">Green &lt; 35 · Amber 35–64 · Red ≥ 65 — local prevention estimate, not an official alert.</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
