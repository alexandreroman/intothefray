package build

import (
	"fmt"
	"strconv"
)

// The types below are the build reports of Result: the problems met while
// generating the packs, the records taken from fallback sources and
// hand-written files, and how much of the packs is localized.

// Unsupported is what the generated packs leave out, a card, a hero, a scenario
// or a part of one, with the reason why. Code is the code of the card or set at
// fault, or the scenario's ID when its definition is at fault as a whole.
type Unsupported struct {
	Code   string
	Name   string
	Pack   string
	Reason string
}

// Fallback is a record taken from mc4db, or from a hand-written record file,
// because the sources before it lack its card.
type Fallback struct {
	Pack string // marvelcdb pack code
	Code string
}

// Coverage counts the faces of the generated packs whose name is translated
// in one language.
type Coverage struct {
	Lang  string
	Faces int // faces of every pack
	Names int // faces whose name is translated, i.e. differs from English
}

// String formats the counts, e.g. "fr: names 2,437/4,027 faces translated".
func (c Coverage) String() string {
	return fmt.Sprintf("%s: names %s/%s faces translated", c.Lang, thousands(c.Names), thousands(c.Faces))
}

// thousands formats a non-negative count with comma separators.
func thousands(n int) string {
	digits := strconv.Itoa(n)
	var formatted []byte
	for i := range len(digits) {
		if i > 0 && (len(digits)-i)%3 == 0 {
			formatted = append(formatted, ',')
		}
		formatted = append(formatted, digits[i])
	}
	return string(formatted)
}
