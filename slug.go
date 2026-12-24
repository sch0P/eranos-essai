// Package slug turns titles into short names for web addresses.
package slug

import "strings"

// Make returns the title in lower case, with a hyphen between words. It keeps the letters a to z and
// the digits, and drops everything else.
func Make(title string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(title) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}
