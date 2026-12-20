package markup_test

import (
	"testing"

	"github.com/sorokin-vladimir/tele/internal/markup"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseSpoilerBecomesSpoilerEntity(t *testing.T) {
	src := "text ||hidden spoiler|| more"
	out, ents := markup.Parse(src)
	// Parse returns plaintext (markers stripped) + entities over plaintext offsets.
	require.Equal(t, "text hidden spoiler more", out)
	found := false
	for _, e := range ents {
		if e.Type == "spoiler" {
			found = true
			assert.Equal(t, 5, e.Offset)
			assert.Equal(t, 14, e.Length)
		}
	}
	assert.True(t, found, "expected a spoiler entity")

	// code/pre content is protected: pipes stay literal, no spoiler entity from them.
	src2 := "`||not a spoiler||`\n```\n||also not||\n```"
	out2, ents2 := markup.Parse(src2)
	assert.Contains(t, out2, "||not a spoiler||")
	assert.Contains(t, out2, "||also not||")
	for _, e := range ents2 {
		assert.NotEqual(t, "spoiler", e.Type)
	}

	// escapable pipe: \| stays literal.
	out3, _ := markup.Parse(`escaped \|literal\|`)
	assert.Equal(t, "escaped |literal|", out3)
}

func TestParseSpoilerNotOpenedOnEdgeWhitespace(t *testing.T) {
	// opener followed by space is not a spoiler opener, like tele's other markers.
	out, ents := markup.Parse("not a spoiler || literal ||")
	assert.Equal(t, "not a spoiler || literal ||", out)
	for _, e := range ents {
		assert.NotEqual(t, "spoiler", e.Type)
	}
}
