package slug

import "testing"

func TestMake(t *testing.T) {
	for title, want := range map[string]string{
		"Hello world":    "hello-world",
		"Go 1.22":        "go-1-22",
		" padded ":       "padded",
		"":               "",
		"a  -  b":        "a-b",
		"a---b":          "a-b",
		"--a, b & c!--":  "a-b-c",
		"one  two   six": "one-two-six",
		" - ":            "",
	} {
		if got := Make(title); got != want {
			t.Errorf("Make(%q) = %q, want %q", title, got, want)
		}
	}
}
