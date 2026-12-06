// Package packstest holds test helpers for the code that reads the embedded
// card packs, or a catalog of its own.
package packstest

import (
	"testing"

	"github.com/alexandreroman/intothefray/internal/pack"
	"github.com/alexandreroman/intothefray/packs"
)

// Catalog returns the catalog of the embedded packs (see packs.Catalog),
// failing the test when they cannot be decoded. It is shared and read-only.
func Catalog(t testing.TB) *pack.Catalog {
	t.Helper()
	cat, err := packs.Catalog()
	if err != nil {
		t.Fatalf("decode the embedded packs: %v", err)
	}
	return cat
}

// CheckSetCopies verifies that every card of the given sets is among cardCodes,
// the code of every card on a table, exactly as many times as its quantity.
// Empty set codes, for the sets a game leaves out, are skipped.
func CheckSetCopies(t testing.TB, cat *pack.Catalog, cardCodes, setCodes []string) {
	t.Helper()
	copies := make(map[string]int)
	for _, code := range cardCodes {
		copies[code]++
	}
	for _, setCode := range setCodes {
		if setCode == "" {
			continue
		}
		set, ok := cat.Set(setCode)
		if !ok {
			t.Fatalf("no set %q", setCode)
		}
		for _, code := range set.Cards {
			card, _, err := cat.Card(code)
			if err != nil {
				t.Fatal(err)
			}
			if got := copies[card.Code]; got != card.Quantity {
				t.Errorf("set %s: %d copies of %s, want %d", setCode, got, card.Code, card.Quantity)
			}
		}
	}
}
