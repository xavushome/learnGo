package main

import (
    "fmt"
    "math/rand"
    "time"
)

type Card struct {
    Value int
    Suit  string
}

type Hand []Card

func main() {
    rand.Seed(time.Now().UnixNano())

    // Создаем и тасуем колоду
    deck := createDeck()
    shuffle(deck)

    // Раздаем карты
    player := dealHand(deck)
    dealer := dealHand(deck)

    fmt.Println("Игрок:", player)
    fmt.Println("Дилер:", dealer)

    // Ставка игрока
    bet := 100

    // Подсчет очков
    playerScore := calculateNiuNiu(player)
    dealerScore := calculateNiuNiu(dealer)

    fmt.Printf("Очки игрока: %d\n", playerScore)
    fmt.Printf("Очки дилера: %d\n", dealerScore)

    // Определение множителя
    playerMultiplier := getMultiplier(playerScore)
    dealerMultiplier := getMultiplier(dealerScore)

    // Вычисление результата
    if playerScore > dealerScore {
        win := bet * playerMultiplier
        fmt.Printf("Игрок победил! Выигрыш: %d\n", win)
    } else if playerScore < dealerScore {
        loss := bet * dealerMultiplier
        fmt.Printf("Игрок проиграл! Потеря: %d\n", loss)
    } else {
        fmt.Println("Ничья! Ставка возвращена.")
    }
}

func createDeck() []Card {
    suits := []string{"♠", "♥", "♦", "♣"}
    var deck []Card
    for _, suit := range suits {
        for v := 1; v <= 13; v++ {
            deck = append(deck, Card{Value: v, Suit: suit})
        }
    }
    return deck
}

func shuffle(deck []Card) {
    rand.Shuffle(len(deck), func(i, j int) {
        deck[i], deck[j] = deck[j], deck[i]
    })
}

func dealHand(deck []Card) Hand {
    return deck[:5]
}

func calculateNiuNiu(hand Hand) int {
    values := make([]int, 5)
    for i, card := range hand {
        if card.Value > 10 {
            values[i] = 10
        } else {
            values[i] = card.Value
        }
    }

    for i := 0; i < 3; i++ {
        for j := i + 1; j < 4; j++ {
            for k := j + 1; k < 5; k++ {
                sum := values[i] + values[j] + values[k]
                if sum%10 == 0 {
                    total := 0
                    for m := 0; m < 5; m++ {
                        if m != i && m != j && m != k {
                            total += values[m]
                        }
                    }
                    score := total % 10
                    if score == 0 {
                        return 10 // Niu Niu
                    }
                    return score
                }
            }
        }
    }
    return 0 // No Niu
}

func getMultiplier(score int) int {
    switch score {
    case 0:
        return 1
    case 1, 2, 3, 4, 5:
        return 1
    case 6, 7:
        return 2
    case 8, 9:
        return 3
    case 10:
        return 4 // Niu Niu
    default:
        return 1
    }
}
