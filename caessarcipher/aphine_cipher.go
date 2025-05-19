package caessarcipher
import (
    "github.com/Yan-Chan-py/caessar_cipher/number_functions"
    "fmt"
)
func affine_shift(n int, a int,b int, m int)int {
    return number_functions.Mod(a * n + b,m)
}
func AffineEncrypt(m string, a int , b int)string {
    en_Alphabet := []rune(ALPHABET_EN)
    gcd,_,_ := number_functions.Gcd(a,len(ALPHABET_EN))
    if  gcd !=1 {
        return "-1"
    }
    fmt.Println(gcd)
    encryptedMessage := make([]rune,len(m))
    for _,l := range []rune(m) {
        if  i := RuneIndex(en_Alphabet,l); i != -1 {
            encryptedMessage = append(encryptedMessage, en_Alphabet[affine_shift(RuneIndex(en_Alphabet,l),a,b,len(ALPHABET_EN))])
        } else {
            encryptedMessage = append(encryptedMessage, l)
        }
    }
    return string(encryptedMessage)

}


func AffineDecrypt(m string, a int, b int) string { 
    en_Alphabet := []rune(ALPHABET_EN)
    inverse := number_functions.ModuloInverse(a,len(en_Alphabet))
    if inverse != -1 {
        return AffineEncrypt(m,inverse, -inverse * b)
    }
    return "cannot decrypt("
    
}
