package fastmatch_test

import (
	"path"
	"strings"
	"testing"

	"github.com/aileron-projects/go-fastmatch"
)

// FuzzMatch compares Match with path.Match.
// For inputs where the two have different semantics, only Match is
// called, to check that it does not panic or return an unexpected error:
// '/' and '[' (path specific syntax) and non-ASCII bytes
// (path.Match("*??", "あ") wrongly returns true).
// The results for these inputs are covered by TestMatch instead.
func FuzzMatch(f *testing.F) {
	f.Add(`f*.ba?*`, `foo.bar`)
	f.Add(`Hello \*!`, `Hello *!`)
	f.Add(`\*?`, `*x`)
	f.Add(`\a\\`, `a\`)
	f.Add(`x\`, `x\`)
	f.Add(`*世?`, `こんにちは世界`)
	f.Add(`\あ?`, "あ\xff")

	f.Fuzz(func(t *testing.T, pattern, target string) {
		got, err := fastmatch.Match(pattern, target)
		if err != nil && (err != fastmatch.ErrBadPattern || got || !strings.HasSuffix(pattern, `\`)) {
			t.Fatalf("Match(%q, %q) = %v, %v; unexpected error", pattern, target, got, err)
		}

		if !isASCII(pattern+target) || strings.ContainsAny(pattern+target, "/[") {
			return
		}
		want, wantErr := path.Match(pattern, target)
		if got != want || (err == nil) != (wantErr == nil) {
			t.Errorf("Match(%q, %q) = %v, %v; path.Match = %v, %v",
				pattern, target, got, err, want, wantErr)
		}
	})
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}
