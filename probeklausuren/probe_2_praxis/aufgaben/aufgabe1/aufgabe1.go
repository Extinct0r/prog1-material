package aufgabe1

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// PrefixBelow10 erwartet eine Liste "list" von Zahlen und liefert
// die längste Teil-Liste, mit der "list" beginnt und die nur Zahlen < 10 enthält.
func PrefixBelow10(list []int) []int {
	out := []int{}

	if len(list) > 0 {
		for _, num := range list {
			if num < 10 {
				out = append(out, num)
			} else {
				break
			}
		}
	}

	return out
}
