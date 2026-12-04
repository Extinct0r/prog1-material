package aufgabe3

import "math"

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CountSquares erwartet eine Liste von Zahlen.
// CountSquares liefert die Anzahl der Quadratzahlen in der Liste.
func CountSquares(list []int) int {
	count := 0

	for _, num := range list {
		if isSquare(num) {
			count += 1
		}
	}

	return count
}

func isSquare(x int) bool {
	sqrtX := int(math.Sqrt(float64(x)))
	return sqrtX*sqrtX == x
}
