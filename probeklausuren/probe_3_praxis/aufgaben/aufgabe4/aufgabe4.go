package aufgabe4

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// Interleave erwartet zwei int-Listen l1 und l2.
// Sie liefert eine Liste, die abwechselnd die Elemente aus l1 und l2 enthält,
// beginnend mit dem ersten Element von l1.
//
// Falls eine Liste länger ist als die andere, sollen ihre übrigen Elemente
// in der ursprünglichen Reihenfolge am Ende angehängt werden.
func Interleave(l1, l2 []int) []int {
	result := []int{}
	lastIndex := 0

	if len(l1) == 0 {
		return l2
	}
	if len(l2) == 0 {
		return l1
	}

	for i, n := range l1 {
		if i < len(l2) {
			result = append(result, n)
			result = append(result, l2[i])
			lastIndex = i
		} else {
			break
		}
	}

	if lastIndex+1 < len(l1) {
		result = append(result, l1[lastIndex+1:]...)
	}
	if lastIndex+1 < len(l2) {
		result = append(result, l2[lastIndex+1:]...)
	}

	return result
}
