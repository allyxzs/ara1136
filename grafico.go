package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders the urgency ladder for fixed scenarios, computed by
// Guide itself. Deterministic byte-for-byte.
func ChartSVG() string {
	scenarios := []struct {
		label string
		in    GuideInput
	}{
		{"sudden loss", GuideInput{[]string{"sudden_loss"}, 0}},
		{"curtain / shadow", GuideInput{[]string{"curtain"}, 0}},
		{"flashes + floaters", GuideInput{[]string{"flashes_floaters"}, 1}},
		{"red + light pain", GuideInput{[]string{"redness", "light_sensitivity"}, 1}},
		{"gradual blur 90d", GuideInput{[]string{"gradual_blur"}, 90}},
		{"dryness + screens", GuideInput{[]string{"dryness", "screen_headache"}, 14}},
	}
	colors := map[string]string{
		"emergency": "#ef4444", "urgent_soon": "#fb923c",
		"book_exam": "#f5b301", "self_care_routine": "#84cc16",
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 500" role="img" aria-label="Vision symptom urgency ladder">` + "\n")
	b.WriteString(`<rect width="880" height="500" fill="#140d02"/><text x="40" y="48" font-family="monospace" font-size="24" font-weight="700" fill="#fff3d6">ARA 1136 — Vision urgency ladder</text>` + "\n")
	rows := []string{"E", "F P", "T O Z", "L P E D", "P E C F D"}
	for i, r := range rows {
		b.WriteString(fmt.Sprintf(`<text x="812" y="%d" text-anchor="middle" font-family="monospace" font-size="%d" font-weight="700" fill="#f5b301" opacity="0.35">%s</text>`+"\n",
			96+i*52, 44-i*7, r))
	}
	for i, sc := range scenarios {
		res, _ := Guide(sc.in)
		y := 84 + i*64
		w := float64(res.UrgencyRank+1) / 4 * 420
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#f7e3b0">%s</text>`, y+24, sc.label))
		b.WriteString(fmt.Sprintf(`<rect x="250" y="%d" width="%.1f" height="36" rx="10" fill="%s"/>`, y, w, colors[res.Urgency]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="15" font-weight="700" fill="#ffffff">%s</text>`+"\n", 262+w, y+24, res.Urgency))
	}
	b.WriteString(`<text x="40" y="478" font-family="monospace" font-size="13" fill="#c9a45c">Educational guide only — not a diagnosis. Sudden symptoms: seek urgent care now.</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
