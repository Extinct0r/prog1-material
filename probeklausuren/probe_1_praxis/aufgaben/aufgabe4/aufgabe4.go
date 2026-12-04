package aufgabe4

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// MaxElements erwartet zwei int-Listen und liefert eine Liste, die an jeder Position
// jeweils das größere der beiden Elemente enthält.
// Falls eine Position nur in einer Liste vorkommt, gilt dieses Element als das größere.
func MaxElements(l1, l2 []int) []int {

	long, short := l1, l2
	if len(l1) < len(l2) {
		long, short = short, long
	}

	out := []int{}

	for index, num := range short {
		if num > long[index] {
			out = append(out, num)
		} else {
			out = append(out, long[index])
		}
	}
	out = append(out, long[len(short):]...)
	return out
}
