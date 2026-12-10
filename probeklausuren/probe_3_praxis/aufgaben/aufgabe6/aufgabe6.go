package aufgabe6

import "slices"

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// Duplicates erwartet eine int-Liste list.
// Die Funktion liefert eine int-Liste mit allen Elementen,
// die in list mehrfach vorkommen.
// Jedes dieser Elemente soll im Ergebnis nur einmal stehen,
// und zwar in der Reihenfolge ihres ersten Vorkommens in list.
func Duplicates(list []int) []int {
	result := []int{}

	for _, n := range list {
		if CountElements(list, n) > 1 {
			if !slices.Contains(result, n) {
				result = append(result, n)
			}
		}
	}
	return result
}

func CountElements(list []int, x int) int {
	count := 0

	for _, i := range list {
		if i == x {
			count++
		}
	}

	return count
}
