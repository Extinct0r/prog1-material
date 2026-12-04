package aufgabe6

import "slices"

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// SymmetricDifference erwartet zwei int-Listen l1 und l2.
// Die Funktion liefert eine int-Liste mit den Elementen,
// die in einer, aber nicht in beiden Listen vorhanden sind.
//
// Die Elemente kommen dabei in der gleichen Reihenfolge vor, wie in den
// Ursprungslisten, mehrfach vorkommende Elemente werden entsprechend wiederholt.
// Die Elemente aus l1 kommen vor denen aus l2 in der Ergebnisliste vor.
func SymmetricDifference(l1, l2 []int) []int {
	out := []int{}

	out = append(out, getUniqueElements(l1, l2)...)
	out = append(out, getUniqueElements(l2, l1)...)

	return out
}

// getUniqueElements liefert eine Liste von Zahlen aus l1, welche nicht auch in l2 vorkommen.
func getUniqueElements(l1, l2 []int) []int {
	out := []int{}
	for _, num := range l1 {
		if !slices.Contains(l2, num) {
			out = append(out, num)
		}
	}
	return out
}
