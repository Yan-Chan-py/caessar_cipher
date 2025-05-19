package main

import (
	// "fmt"
	//
	// "github.com/Yan-Chan-py/caessar_cipher/number_functions"
	"fmt"

	"github.com/Yan-Chan-py/caessar_cipher/number_functions"
)
func main () {
    mod_inv := number_functions.ModuloInverse(7,1696 * 4176)
    fmt.Println(mod_inv)
    fmt.Println(number_functions.BinaryPower(3403093,6070711,7088369))
    
}

