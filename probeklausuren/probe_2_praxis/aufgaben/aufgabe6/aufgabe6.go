package aufgabe6

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// DuplicateSinglets erwartet eine int-Liste list.
// Die Funktion liefert eine int-Liste, bei der alle Elemente,
// die in list nur einmal vorkommen, verdoppelt sind,
// also zwei Mal hintereinander stehen.
// Elemente, die schon in list mehrfach vorkommen, sollen wie sie sind
// ins Ergebnis übertragen werden.
func DuplicateSinglets(list []int) []int {
	out := []int{}

	for _, num := range list {
		out = append(out, num)
		if Count(list, num) == 1 {
			out = append(out, num)
		}
	}

	return out
}

func Count(list []int, x int) int {
	count := 0
	for _, num := range list {
		if num == x {
			count += 1
		}
	}
	return count
}
