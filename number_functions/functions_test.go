package number_functions

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPrime(t *testing.T) {
    assert.Equal(t,IsPrime(10), false)
    assert.Equal(t, IsPrime(11), true)
    assert.Equal(t,IsPrime(2),true)

}

func TestBinPower(t *testing.T) {
    assert.Equal(t,BinaryPower(2,3,5),3)

}
