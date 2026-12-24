// Package slug turns titles into short names for web addresses.
package slug

import "strings"

// plain maps accented lower-case Latin letters to their plain form.
var plain = map[rune]string{
	'à': "a", 'á': "a", 'â': "a", 'ã': "a", 'ä': "a", 'å': "a",
	'æ': "ae",
	'ç': "c",
	'è': "e", 'é': "e", 'ê': "e", 'ë': "e",
	'ì': "i", 'í': "i", 'î': "i", 'ï': "i",
	'ñ': "n",
	'ò': "o", 'ó': "o", 'ô': "o", 'õ': "o", 'ö': "o", 'ø': "o",
	'œ': "oe",
	'ù': "u", 'ú': "u", 'û': "u", 'ü': "u",
	'ý': "y", 'ÿ': "y",
	'ß': "ss",
}

// Make returns the title in lower case, with a single hyphen between words. Accented Latin letters are
// turned into their plain letter first. It keeps the letters a to z and the digits; any run of other
// characters becomes one hyphen, and none is left at either end.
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
		case plain[r] != "":
			if pending && b.Len() > 0 {
				b.WriteByte('-')
			}
			pending = false
			b.WriteString(plain[r])
		default:
			pending = true
		}
	}
	return b.String()
}
