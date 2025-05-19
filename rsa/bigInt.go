package rsa

import (
	"bytes"
	"fmt"
	"strconv"

	"github.com/Yan-Chan-py/caessar_cipher/number_functions"
)

func StringToBase2(s string,k int) string {
    
    var buf bytes.Buffer
    for i := 0; i < len(s); i++ {
        fmt.Fprintf(&buf, "%d",s[i] + 10)
    }
    partlength,Mod := buf.Len()/k,number_functions.Mod(buf.Len(),k)
    fmt.Println(buf.String())
    
    storage := make([]string,partlength + 1)
    fmt.Println(partlength)
    for i := 0 ; i <= partlength ; i++ {
        storage[i] = string(buf.Next(k))

    }
    fmt.Println(storage,Mod)
    return buf.String()
    
    
}

func StringToNumber(s string,k int)int {
    var result int
    length := len(s)

    result = 1
    for _,i := range s {
        number ,_ := strconv.ParseInt(string(i),10,32)
        result += number_functions.BinaryPower(10,length - 1,k) * int(number)
        length--
    }

    return result

}
