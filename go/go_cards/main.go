package main

import "fmt"

func main() {
	card := newCard()
	cardNumber := newCardNumber()
	fmt.Println(card)
	fmt.Println("Card Number:", cardNumber)

	cardsValue := deck{"Ace of Spades", "Two of Hearts", "Three of Diamonds", newCard()}
	cardsValue.print()
	cardsValue = append(cardsValue, "Four of Clubs")
	fmt.Println("Updated Cards Value:", cardsValue)

	cardsValue.printWithIndex()

	cards := newDeck()
	cards.print()

	hand, remainingDeck := deal(cards, 5)

	// Print the hand dealt and the remaining deck
	fmt.Println("Hand dealt:")
	hand.print()

	// Print the remaining deck
	fmt.Println("Remaining deck:")
	remainingDeck.print()

	title, pages := getBookInfo()

	fmt.Println("Book Title:", title)
	fmt.Println("Number of Pages:", pages)

	color1, color2, color3 := colors()

	fmt.Println(color1, color2, color3)

	c := color("Red")

	fmt.Println(c.describe("is an awesome color"))

}

func newCard() string {
	return "Five of Diamonds"
}

func newCardNumber() int {
	return 5
}
