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

}

func newCard() string {
	return "Five of Diamonds"
}

func newCardNumber() int {
	return 5
}
