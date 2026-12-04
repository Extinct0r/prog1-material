package aufgabe3

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// LongestOddRun erwartet eine Liste von Zahlen und liefert die Länge der
// längsten Folge direkt aufeinanderfolgender ungerader Zahlen.
func LongestOddRun(list []int) int {
	longest := 0
	current := 0
	for _, num := range list {
		if num%2 != 0 {
			current += 1
			if longest < current {
				longest = current
			}
		} else {
			current = 0
		}
	}
	return longest
}
