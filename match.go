package fastmatch

import (
	"errors"
	"unicode/utf8"
)

// ErrBadPattern indicates that the pattern is malformed.
var ErrBadPattern = errors.New("go-fastmatch/fastmatch: bad pattern")

// Match reports whether str matches the pattern.
// Match is a simpler and faster alternative to
// [path.Match] and [path/filepath.Match].
// Unlike them, it is not specific to paths: '*' also matches '/'.
// The only possible error is [ErrBadPattern], which is returned
// when the pattern ends with an unescaped '\\'.
//
// Match is UTF-8 aware: '?' matches a single UTF-8 encoded character
// (rune), which may consist of multiple bytes. A byte that is not part
// of a valid UTF-8 sequence is treated as a single character.
//
// The pattern syntax is:
//
//	pattern:
//		{ term }
//	term:
//		'*'         matches any sequence of characters (including empty)
//		'?'         matches any single character (rune)
//		c           matches character c (c != '*', '?', '\\')
//		'\\' c      matches character c
func Match(pattern, str string) (bool, error) {
	if countByteRight(pattern, '\\')%2 == 1 {
		return false, ErrBadPattern // The only error case.
	}

	var star bool
	var chunk string
Loop:
	for len(pattern) > 0 {
		star, chunk, pattern = scanChunk(pattern)
		if star {
			if chunk == "" {
				return true, nil
			}
			// Advance by rune so that matching never starts
			// in the middle of a multi-byte character.
			for i := 0; i <= len(str); i += runeLen(str[i:]) {
				if ok, rest := matchChunk(chunk, str[i:]); ok {
					if len(pattern) == 0 && len(rest) > 0 {
						continue
					}
					str = rest
					continue Loop
				}
			}
			return false, nil
		} else {
			ok, rest := matchChunk(chunk, str)
			if !ok {
				return false, nil
			}
			str = rest
		}
	}
	return str == "", nil
}

// scanChunk splits off the leading chunk of the given pattern.
// It returns star=true if the pattern begins with one or more '*'
// (consecutive stars are treated as one), the chunk that follows
// up to the next unescaped '*', and the rest of the pattern.
// The chunk syntax is:
//
//	chunk:
//		{ term }
//	term:
//		'?'         matches any single character (rune)
//		c           matches character c (c != '*', '?', '\\')
//		'\\' c      matches character c
//
// Some examples of input/output are:
//
//	?        : false, "?", ""
//	?foo     : false, "?foo", ""
//	?foo*bar : false, "?foo", "*bar"
//	?foo?bar : false, "?foo?bar", ""
//	*        : true, "", ""
//	*foo     : true, "foo", ""
//	*foo*bar : true, "foo", "*bar"
//	*foo?bar : true, "foo?bar", ""
//	foo      : false, "foo", ""
//	foo*     : false, "foo", "*"
//	foo?     : false, "foo?", ""
//	foo*bar  : false, "foo", "*bar"
//	foo?bar  : false, "foo?bar", ""
func scanChunk(pattern string) (star bool, chunk, rest string) {
	escape := false
	for len(pattern) > 0 {
		if pattern[0] == '*' {
			star = true
			pattern = pattern[1:]
			continue
		}
		break
	}
	for i := 0; i < len(pattern); i++ {
		if escape {
			escape = false
			continue
		}
		switch pattern[i] {
		case '*':
			return star, pattern[:i], pattern[i:]
		case '\\':
			escape = true
		}
	}
	return star, pattern, ""
}

// matchChunk reports whether a prefix of the target string
// matches the chunk, and returns the remaining part of the target.
// The returned rest is meaningful only when ok is true.
// The chunk must not end with an unescaped '\\';
// Match guarantees this by returning [ErrBadPattern] beforehand.
// The chunk syntax is:
//
//	chunk:
//		{ term }
//	term:
//		'?'         matches any single character (rune)
//		c           matches character c (c != '*', '?', '\\')
//		'\\' c      matches character c
func matchChunk(chunk, target string) (ok bool, rest string) {
	for len(chunk) > 0 {
		if len(target) == 0 {
			return false, ""
		}
		switch chunk[0] {
		case '?':
			chunk = chunk[1:]
			target = target[runeLen(target):]
			continue
		case '\\':
			// Skip the '\\' and fall through (no continue) to the literal
			// comparison below, so the escaped byte is consumed in this
			// same iteration and never re-evaluated by this switch.
			// Therefore no escape state needs to be carried over to the
			// next iteration.
			chunk = chunk[1:]
			if len(chunk) == 0 {
				// Unreachable from Match, which rejects a trailing '\\'
				// with ErrBadPattern beforehand.
				return false, target
			}
		}
		// Literal comparison: a normal byte, or the byte escaped by '\\'.
		if chunk[0] == target[0] {
			chunk = chunk[1:]
			target = target[1:]
			continue
		}
		return false, target
	}
	return true, target
}

// runeLen returns the byte length of the first rune in s.
// It returns 1 if s is empty or starts with an invalid UTF-8 sequence.
func runeLen(s string) int {
	if len(s) == 0 || s[0] < utf8.RuneSelf {
		return 1 // Fast path for ASCII.
	}
	_, n := utf8.DecodeRuneInString(s)
	return n
}

// countByteRight counts the number of consecutive b
// at the end of s.
// For example, countByteRight("abcc",'c') returns 2.
func countByteRight(s string, b byte) int {
	n := 0
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == b {
			n += 1
		} else {
			break
		}
	}
	return n
}
