// Package slug turns titles into short names for web addresses.
package slug

import "strings"

// Make returns the title in lower case, with a single hyphen between words. It keeps the letters a to z
// and the digits; any run of other characters becomes one hyphen, and none is left at either end.
func Make(title string) string {
	var b strings.Builder
	pending := false
	for _, r := range strings.ToLower(title) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			if pending && b.Len() > 0 {
				b.WriteByte('-')
			}
			pending = false
			b.WriteRune(r)
		default:
			pending = true
		}
	}
	return b.String()
}
