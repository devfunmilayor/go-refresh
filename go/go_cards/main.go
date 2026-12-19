package main

import (
	"errors"
	"fmt"
)

func main() {
	fmt.Println("Connecting to host:", HOST)
	fmt.Println("Days of the week: ", sunday, monday, tuesday, wednesday, thursday, friday, saturday)

	printLogName(LogLevelTrace)
	printLogName(LogLevelDebug)
	printLogName(LogLevelInfo)
	printLogName(LogLevelWarn)
	printLogName(LogLevelError)

	card := newCard()
	invalidCard, err := newInvalidCard()
	if err != nil {
		fmt.Println("Card error:", err)
	} else {
		fmt.Println("Invalid card:", invalidCard)
	}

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

	changeTheWorkingDirectory()

}

func newCard() string {
	return "Five of Diamonds"
}

func newInvalidCard() (string, error) {
	return "", errors.New("invalid card")
}

func newCardNumber() int {
	return 5
}
