package unit

import (
	"strings"
	"testing"
	"unicode/utf8"

	tooloutput "github.com/compresr/context-gateway/internal/pipes/tool_output"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtractVerbatimPrefix_ASCIIBoundaries(t *testing.T) {
	yaml := strings.Repeat("key: value\n", 400)
	prefix, tail := tooloutput.ExtractVerbatimPrefix(yaml, "yaml", 50)
	require.NotEmpty(t, tail)
	assert.Equal(t, yaml, prefix+tail)
	assert.True(t, strings.HasSuffix(prefix, "\n"))

	js := "[" + strings.Repeat(`{"a":1},`, 400) + `{"a":2}]`
	prefix, tail = tooloutput.ExtractVerbatimPrefix(js, "json", 50)
	require.NotEmpty(t, tail)
	assert.Equal(t, js, prefix+tail)
	assert.Contains(t, ",}]", prefix[len(prefix)-1:])
}

func TestExtractVerbatimPrefix_MultiByteNoBoundary(t *testing.T) {
	inputs := map[string]struct{ format, content string }{
		"yaml-cjk":   {"yaml", "text: " + strings.Repeat("日本語", 2000)},
		"json-cjk":   {"json", `{"text": "` + strings.Repeat("日本語", 2000) + `"}`},
		"xml-cjk":    {"xml", "<a>" + strings.Repeat("日本語", 2000) + "</a>"},
		"yaml-emoji": {"yaml", "text: " + strings.Repeat("😀", 2000)},
		"json-emoji": {"json", `{"text": "` + strings.Repeat("😀", 2000) + `"}`},
	}
	for name, in := range inputs {
		for _, prefixTokens := range []int{1, 2, 3, 5, 7, 13, 50, 200} {
			prefix, tail := tooloutput.ExtractVerbatimPrefix(in.content, in.format, prefixTokens)
			if !utf8.ValidString(prefix) || !utf8.ValidString(tail) || prefix+tail != in.content {
				t.Fatalf("%s prefixTokens=%d: split broke UTF-8 or lost bytes (prefix valid=%v tail valid=%v lossless=%v)",
					name, prefixTokens, utf8.ValidString(prefix), utf8.ValidString(tail), prefix+tail == in.content)
			}
		}
	}
}

func TestExtractVerbatimPrefix_TargetInsideFirstRune(t *testing.T) {
	for _, r := range []string{"日", "😀"} {
		content := strings.Repeat(r, 3000)
		prefix, tail := tooloutput.ExtractVerbatimPrefix(content, "yaml", 1)
		require.NotEmpty(t, tail, "content must be split")
		assert.True(t, utf8.ValidString(prefix))
		assert.True(t, utf8.ValidString(tail))
		assert.Equal(t, content, prefix+tail)
		assert.NotEmpty(t, prefix, "prefix must keep at least the first rune")
	}
}
