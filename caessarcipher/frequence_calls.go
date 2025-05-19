package caessarcipher
import (
)

func FreqEncrypt(s string) string {
    runes := []rune(s) // Перетворюємо рядок на масив рун (Unicode-символів)
    half := len(runes) / 2
    oddCounter := 0
    encrypted := make([]rune, len(runes))
    counter := 0

    for i := 0; i < len(runes); i++ {
        if i%2 == 1 {
            encrypted[counter] = runes[i]
            counter++
        } else {
            encrypted[half+oddCounter] = runes[i]
            oddCounter++
        }
    }

    return string(encrypted)
}

