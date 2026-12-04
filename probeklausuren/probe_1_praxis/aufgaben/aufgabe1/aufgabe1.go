package aufgabe1

import "strings"

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// ShortestAbc erwartet eine Liste von Strings und liefert
// das kürzeste Element, das mit der Buchstabenfolge "abc" beginnt.
// Liefert den leeren String, falls es kein solches Element gibt.
func ShortestAbc(list []string) string {
	shortest := ""
	for _, s := range list {
		if strings.HasPrefix(s, "abc") {
			if len(s) < len(shortest) || shortest == "" {
				shortest = s
			}
		}
	}
	return shortest
}
