package aufgabe4

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// ElementSums erwartet zwei int-Listen l1 und l2.
// Sie liefert eine Liste, die an jeder Position
// jeweils die Summe der beiden Elemente enthält.
//
// Annahmen für die Berechnung:
// Falls eine Liste kürzer ist als die andere, soll für die Berechnung der
// hinteren Werte ihr letztes Element verwendet werden.
// Für leere Listen soll für die Berechnung ggf. 0 verwendet werden.
func ElementSums(l1, l2 []int) []int {
	out := []int{}

	longer, shorter := l1, l2
	if len(l1) < len(l2) {
		longer, shorter = shorter, longer
	}

	for index, num := range shorter {
		out = append(out, num+longer[index])
	}

	for _, num := range longer[len(shorter):] {
		out = append(out, num+shorter[len(shorter)-1])
	}

	return out
}
