package aufgabe3

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CountPalindromes erwartet eine Liste von Strings.
// CountPalindromes liefert die Anzahl der Palindrome in der Liste,
// also der Strings, die vorwärts und rückwärts gelesen gleich sind.
// Groß- und Kleinschreibung wird dabei unterschieden.
// Der leere String gilt ebenfalls als Palindrom.
func CountPalindromes(list []string) int {
	result := 0
	for _, s := range list {
		if isPalindrome(s) {
			result++
		}
	}
	return result
}

func isPalindrome(text string) bool {
	reversedText := ""
	for i := len(text) - 1; i >= 0; i-- {
		reversedText += string(text[i])
	}
	return reversedText == text
}
