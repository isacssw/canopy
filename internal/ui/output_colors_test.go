package ui

import "testing"

// Expected colours are the default theme's: #e3ece6 text, #9aaca1 muted,
// #f2777a red, #6cb8e6 blue, #a6d46a green.
func TestAdaptiveMapsExtendedColours(t *testing.T) {
	const (
		text  = "38;2;227;236;230"
		muted = "38;2;154;172;161"
		red   = "38;2;242;119;122"
		blue  = "38;2;108;184;230"
		green = "38;2;166;212;106"
	)
	cases := map[string]string{
		// Colour index 0 and a zero red channel used to crash Canopy.
		"\x1b[38;5;0m":              "\x1b[" + text + "m",
		"\x1b[38;2;0;128;255m":      "\x1b[" + blue + "m",
		"\x1b[38;5;203m":            "\x1b[" + red + "m",
		"\x1b[38;5;245m":            "\x1b[" + muted + "m",
		"\x1b[38;2;152;195;121m":    "\x1b[" + green + "m",
		"\x1b[38:2::152:195:121m":   "\x1b[" + green + "m",
		"\x1b[38:5:203m":            "\x1b[" + red + "m",
		"\x1b[1;38;5;203;4m":        "\x1b[1;" + red + ";4m",
		"\x1b[48;2;0;95;0m":         "\x1b[49m",
		"\x1b[48;5;0;38;5;203m":     "\x1b[49;" + red + "m",
		"\x1b[58;2;0;128;255m":      "\x1b[58" + blue[2:] + "m",
		"\x1b[4:3m":                 "\x1b[4:3m", // a curly underline isn't "underline, italic"
		"\x1b[38;0m":                "",          // no colour named; must not turn into a reset
		"\x1b[0m":                   "\x1b[0m",
		"\x1b[m":                    "\x1b[0m",
		"\x1b[38;5;0mx\x1b[0m\ny z": "\x1b[" + text + "mx\x1b[0m\ny z",
	}
	for in, want := range cases {
		if got := remapANSIForTheme(in, ThemeByName("canopy")); got != want {
			t.Errorf("remapANSIForTheme(%q) = %q, want %q", in, got, want)
		}
	}
}
