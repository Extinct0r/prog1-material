package deck

import "fmt"

func ExampleNew() {
	d := New32()

	fmt.Println(len(d.Cards))

	c1 := d.Cards[0]
	c2 := d.Cards[1]
	c3 := d.Cards[2]
	c4 := d.Cards[3]

	fmt.Println(c1.Rank, c1.Suit)
	fmt.Println(c2.Rank, c2.Suit)
	fmt.Println(c3.Rank, c3.Suit)
	fmt.Println(c4.Rank, c4.Suit)

	// Output:
	// 32
	// 7 ♦
	// 7 ❤
	// 7 ♠
	// 7 ♣
}

func ExampleShuffle() {
	d := New32()
	d.Shuffle()
	fmt.Println(d.Cards[:3])

	// Output:

}
