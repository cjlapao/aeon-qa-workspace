package greet

import (
	"strconv"
	"testing"
)

// TestGreet drives Greet over a table of names. Every expected value is written
// as a literal, never rebuilt with fmt, so a typo in the package's format
// string surfaces as a failure instead of being reproduced on both sides of the
// comparison. Subtests are named with strconv.Quote so the empty and
// whitespace-only cases are still distinguishable in -v output.
func TestGreet(t *testing.T) {
	tests := []struct {
		name string // the input handed to Greet
		want string // the exact greeting expected back
	}{
		{name: "Alice", want: "Hello, Alice!"},             // the specified normal case
		{name: "", want: "Hello, world!"},                  // the specified empty case
		{name: "  ", want: "Hello,   !"},                   // whitespace-only is NOT empty
		{name: "Mary O'Neil", want: "Hello, Mary O'Neil!"}, // an apostrophe needs no escaping
		{name: "日本語", want: "Hello, 日本語!"},                 // non-ASCII passes through unchanged
		{name: "world", want: "Hello, world!"},             // a literal "world" name is not special
	}

	for _, tt := range tests {
		t.Run(strconv.Quote(tt.name), func(t *testing.T) {
			got := Greet(tt.name)
			if got != tt.want {
				t.Errorf("Greet(name=%q) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

// TestGreetIn drives GreetIn over a table of (name, lang) pairs. As in
// TestGreet, every expected greeting is a literal rather than a value rebuilt
// with fmt, so a wrong format string in the package fails the test instead of
// being mirrored by it. The language column covers each supported code, the
// documented English fallback for an unsupported code, and the near-miss
// variants (wrong case, a regional suffix, surrounding spaces) that exact
// matching must send to English. Subtests are named with strconv.Quote on both
// fields so the empty-name and empty-language rows stay readable in -v output.
func TestGreetIn(t *testing.T) {
	tests := []struct {
		name string // the input handed to GreetIn as the name
		lang string // the language code handed to GreetIn
		want string // the exact greeting expected back
	}{
		// The two supported languages.
		{name: "Alice", lang: "en", want: "Hello, Alice!"},
		{name: "Alice", lang: "pt", want: "Olá, Alice!"},
		{name: "Ana", lang: "pt", want: "Olá, Ana!"},

		// The empty name takes the language's own no-name greeting.
		{name: "", lang: "en", want: "Hello, world!"},
		{name: "", lang: "pt", want: "Olá, mundo!"},

		// Whitespace-only is a name, not the empty name, in either language.
		{name: "  ", lang: "en", want: "Hello,   !"},
		{name: "  ", lang: "pt", want: "Olá,   !"},

		// Fallback to English for anything unsupported: an unknown code, the
		// empty language, a wrong-case or regional code, and a code carrying
		// whitespace. Each row's want is the English greeting the fallback
		// must produce.
		{name: "Alice", lang: "fr", want: "Hello, Alice!"},
		{name: "Alice", lang: "", want: "Hello, Alice!"},
		{name: "Alice", lang: "EN", want: "Hello, Alice!"},
		{name: "Alice", lang: "Pt", want: "Hello, Alice!"},
		{name: "Alice", lang: "pt-PT", want: "Hello, Alice!"},
		{name: "Alice", lang: " pt", want: "Hello, Alice!"},
		{name: "Alice", lang: "english", want: "Hello, Alice!"},

		// The fallback also carries the empty-name case: an unsupported
		// language with no name is Greet(""), not the Portuguese one.
		{name: "", lang: "fr", want: "Hello, world!"},
		{name: "", lang: "", want: "Hello, world!"},

		// Non-ASCII and punctuation pass through the language branch untouched.
		{name: "日本語", lang: "pt", want: "Olá, 日本語!"},
		{name: "Mary O'Neil", lang: "pt", want: "Olá, Mary O'Neil!"},

		// A name that collides with a language code is still just a name.
		{name: "pt", lang: "pt", want: "Olá, pt!"},
	}

	for _, tt := range tests {
		t.Run(strconv.Quote(tt.name)+"/"+strconv.Quote(tt.lang), func(t *testing.T) {
			got := GreetIn(tt.name, tt.lang)
			if got != tt.want {
				t.Errorf("GreetIn(name=%q, lang=%q) = %q, want %q", tt.name, tt.lang, got, tt.want)
			}
		})
	}
}

// TestSupportedLanguageCodes pins the exported language codes. They are part
// of the package's API — a CLI listing its supported set prints them — so
// renaming either one is a breaking change this test turns into a failure with
// the offending value in the message.
func TestSupportedLanguageCodes(t *testing.T) {
	if English != "en" {
		t.Errorf(`English = %q, want "en"`, English)
	}
	if Portuguese != "pt" {
		t.Errorf(`Portuguese = %q, want "pt"`, Portuguese)
	}
	// The codes must be the exact strings the switch in GreetIn matches, so
	// asking by constant must behave like asking by literal.
	for _, tt := range []struct {
		lang string
		want string
	}{
		{English, "Hello, Alice!"},
		{Portuguese, "Olá, Alice!"},
	} {
		if got := GreetIn("Alice", tt.lang); got != tt.want {
			t.Errorf("GreetIn(%q, %q) = %q, want %q", "Alice", tt.lang, got, tt.want)
		}
	}
}

// TestGreetInEnglishIsGreet locks the documented invariant that the English
// path of GreetIn is Greet itself: for every name in the table, asking for
// "en", asking for an unsupported code, and calling Greet must agree. A
// separate English literal added to GreetIn later would fail here even though
// TestGreetIn's own rows would still pass at that moment.
func TestGreetInEnglishIsGreet(t *testing.T) {
	names := []string{"Alice", "", "  ", "world", "Olá, world!", "日本語"}

	for _, name := range names {
		t.Run(strconv.Quote(name), func(t *testing.T) {
			want := Greet(name)
			if got := GreetIn(name, "en"); got != want {
				t.Errorf(`GreetIn(name=%q, lang="en") = %q, want Greet(name) = %q`, name, got, want)
			}
			if got := GreetIn(name, "klingon"); got != want {
				t.Errorf(`GreetIn(name=%q, lang="klingon") = %q, want Greet(name) = %q`, name, got, want)
			}
		})
	}
}
