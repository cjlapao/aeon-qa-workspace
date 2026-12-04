// Package greet produces greetings in the supported languages.
//
// Greet is the English entry point and owns the English greeting strings;
// GreetIn picks a language and delegates its English path — and every unknown
// language — to Greet rather than repeating a literal. Only the Go standard
// library is imported here.
package greet

import "fmt"

// English and Portuguese are the language codes GreetIn recognises. They are
// exported so a caller (or a CLI usage string) can list the supported set
// without hard-coding it a second time.
const (
	English    = "en"
	Portuguese = "pt"
)

// Formats for every non-English language, kept next to the codes they belong
// to. There is deliberately no English entry: Greet owns the English strings
// and GreetIn must call it, so the format cannot drift from the one greeting
// the package documents.
const portugueseFormat = "Olá, %s!"

// englishFormat is the single source of truth for the English greeting: the
// greeting word, the caller's name, and a trailing exclamation mark.
// GreetIn must reuse Greet rather than repeat this literal.
const englishFormat = "Hello, %s!"

// emptyNameGreeting is returned when the caller supplies no name at all.
const emptyNameGreeting = "Hello, world!"

// emptyNameGreetingPT is the Portuguese equivalent, used only by the
// Portuguese branch of GreetIn; the two languages do not share an empty-name
// string because each greets a different word.
const emptyNameGreetingPT = "Olá, mundo!"

// Greet returns the English greeting for a non-empty name — the greeting word,
// the name passed through unchanged, and an exclamation mark — and
// emptyNameGreeting when name is the empty string.
//
// Only exact emptiness is special-cased. A name made of spaces is still a name,
// and a caller actually named "world" is not special. Nothing is trimmed,
// case-folded or otherwise normalized.
func Greet(name string) string {
	if name == "" {
		return emptyNameGreeting
	}
	return fmt.Sprintf(englishFormat, name)
}

// GreetIn returns the greeting for name in lang, and falls back to the English
// greeting for any language the package does not support.
//
// The recognized codes are "en" (English) and "pt" (Portuguese); matching is
// exact — "EN", "pt-PT" and " pt" are all unsupported and therefore take the
// English path, as does the empty string. A name that is the empty string
// produces that language's own greeting with no name in it: GreetIn("", "pt")
// is "Olá, mundo!", while any other language takes Greet's no-name greeting.
//
// The English branch calls Greet rather than repeating the English literals,
// so the two entry points cannot drift apart.
func GreetIn(name, lang string) string {
	switch lang {
	case Portuguese:
		if name == "" {
			return emptyNameGreetingPT
		}
		return fmt.Sprintf(portugueseFormat, name)
	default:
		// "en" and every unsupported code land here: the English greeting is
		// owned by Greet, including its empty-name case.
		return Greet(name)
	}
}
