package aufgabe2

import (
	"slices"
)

/* AUFGABENSTELLUNG: Vervollständigen Sie unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// FilterDigits erwartet einen String s und liefert einen String zurück,
// der aus s entsteht, indem alle Ziffern entfernt werden.
// Alle anderen Zeichen sollen unverändert bleiben.
func FilterDigits(s string) string {
	digits := []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"}
	out := ""

	for _, r := range s {
		if !slices.Contains(digits, string(r)) {
			out += string(r)
		}
	}

	return out
}
