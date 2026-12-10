package aufgabe1

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// EvenSuffix erwartet eine Liste "list" von Zahlen und liefert
// die längste Teil-Liste, mit der "list" endet und die nur gerade Zahlen enthält.
func EvenSuffix(list []int) []int {
	result := []int{}
	if len(list) > 0 {
		lastIndex := len(list)
		for i := len(list) - 1; i >= 0; i-- {
			if list[i]%2 == 0 {
				lastIndex = i
			} else {
				break
			}
		}
		result = list[lastIndex:]
	}
	return result
}
