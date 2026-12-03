package deck

import (
	"2026_12_03/karten/card"
	"2026_12_03/karten/rank"
	"2026_12_03/karten/suit"
	"math/rand/v2"
)

type Deck struct {
	Cards []card.Card
}

func New32() Deck {
	d := Deck{
		Cards: make([]card.Card, 0, 32),
	}
	for r := rank.Sieben; r <= rank.Ass; r++ {
		for s := suit.Karo; s <= 3; s++ {
			c := card.New(r, s)
			d.Cards = append(d.Cards, c)
		}
	}

	return d
}

func (d *Deck) Shuffle() {
	newCards := []card.Card{d.Cards[0]}

	for _, c := range d.Cards[1:] {
		newPos := rand.IntN(len(newCards))
		temp := make([]card.Card, len(newCards[newPos:]))
		copy(temp, newCards[newPos:])
		newCards = append(newCards[:newPos], c)
		newCards = append(newCards, temp...)
	}

	d.Cards = newCards
}
