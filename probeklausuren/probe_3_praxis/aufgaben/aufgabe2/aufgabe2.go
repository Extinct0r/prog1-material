package aufgabe2

import "strings"

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CollapseRepeats erwartet einen String s und liefert einen String zurück,
// der aus s entsteht, indem jede Folge direkt aufeinanderfolgender
// gleicher Zeichen durch ein einzelnes dieser Zeichen ersetzt wird.
// Alle anderen Zeichen sollen unverändert bleiben.
func CollapseRepeats(s string) string {
	result := ""
	for i, c := range s {
		if !strings.HasPrefix(s[i+1:], string(c)) {
			result += string(c)
		}
	}
	return result
}
