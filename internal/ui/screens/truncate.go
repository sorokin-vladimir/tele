package screens

import (
	"github.com/charmbracelet/x/ansi"
)

// keepTail cuts the start of text so what remains fits in budget terminal
// cells, with a leading "…" standing for what was cut. Whole grapheme clusters
// go, so an emoji or a wide character is never split at the cut.
func keepTail(text string, budget int) string {
	if budget <= 0 {
		return ""
	}
	w := ansi.StringWidth(text)
	if w <= budget {
		return text
	}
	if budget == 1 {
		return "…"
	}
	rem := text
	for rem != "" && w > budget-1 {
		cluster, cw := ansi.FirstGraphemeCluster(rem, ansi.GraphemeWidth)
		if cluster == "" {
			break
		}
		rem = rem[len(cluster):]
		w -= cw
	}
	return "…" + rem
}
