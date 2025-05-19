package caessarcipher
import (
    "github.com/Yan-Chan-py/caessar_cipher/number_functions"
)
const ALPHABET_EN = "abcdefghijklmnopqrstuvwxyz"
const ALPHABET_UA = "абвгґдеєжзиіїйклмнопрстуфхцчшщьюя"

func RuneIndex(runes []rune, char rune)int {
    for i,l := range runes {
        if l == char {
            return i
        }
    }
    return -1
}

func Encrypt(text string, shift int) string {
    EN_RUNES := []rune(ALPHABET_EN)
    UA_RUNES := []rune(ALPHABET_UA)
    var encryptedText []rune
    for  _,l  := range []rune(text) {
        if index := RuneIndex(EN_RUNES,l); index != -1 {
            encryptedText = append(encryptedText,EN_RUNES[number_functions.Mod(index + shift,len(EN_RUNES))] )

        } else if index = RuneIndex(UA_RUNES,l); index != -1 {
            encryptedText = append(encryptedText,UA_RUNES[number_functions.Mod(index + shift,len(UA_RUNES))] )

        } else {
            encryptedText = append(encryptedText, l)
        }
    }
    return string(encryptedText)
}

func Decrypt(text string, shift int) string {
    return Encrypt(text,-shift)
}


func Hack(message string)[]string {
    messages := make([]string,len(ALPHABET_EN))
    for i := 1; i < len(ALPHABET_EN); i++ {
        messages= append(messages,Decrypt(message,-i))
    }
    return messages
}


func Hack_UA(message string)[]string {
    messages := make([]string,len(ALPHABET_UA))
    for i := 0; i < len(ALPHABET_UA); i++ {
        messages= append(messages,Decrypt(message,-i))
    }
    return messages
}
