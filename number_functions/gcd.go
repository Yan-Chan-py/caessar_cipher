package number_functions

import (
	// "fmt"
	"fmt"
	"math/rand"
)


func abs (a N) N {
    if a >= 0 {
        return a
    }
    return -a
}

func Mod(a int , b int) int {
    if a < 0 {
        return abs(b) + a % b
    } 
    return a % b
}

func Gcd(a int , b int )(int,int,int) {
    sgna,sgnb := 1,1

    if a < 0 {
        sgna = -1
        a = abs(a)
    }
    if b < 0 {
        b = abs(b)
        sgnb = -1

    }
    s0 := 0
    s1 := 1
    t0 := 1
    t1 := 0
    var q int

    if a == 0 {
        return abs(b),-1,1
    }
    for b != 0 {
        q = a/b
        a,b = b , Mod(a,b)
        s0, s1 = s1 , s0 - q*s1
        t0, t1 = t1, t0 - q*t1


    }
    return a , sgna * t0 ,s0 * sgnb
    
}


func IsPrime(n int) bool {
    if abs(n) == 2 {return true}
    for i := 2; i <= n/2 + 1; i++ {
        if Mod(n,i) == 0 {
        return false
        }
    }
    return true
}

func PrimeGenerator(n int) []int {
    isPrime := make([]bool, n+1)
    for i := 2; i <= n; i++ {
        isPrime[i] = true
    }

    for p := 2; p*p <= n; p++ {
        if isPrime[p] {
            for i := p * p; i <= n; i += p {
                isPrime[i] = false
            }
        }
    }

    primes := []int{}
    for i := 2; i <= n; i++ {
        if isPrime[i] {
            primes = append(primes, i)
        }
    }
    return primes
}

func ModuloInverse(a int , mod int) int {
    gcd, inverse,_  := Gcd(a,mod)
    if gcd != 1 {
        return -1
    }
    return Mod(inverse, mod)
}


func BinaryPower(a int, b int,m int) int {
    if b == 0 {
        return 1 
    }
    var res int = 1

    if b % 2 == 0 {
        res =  BinaryPower(a, b/2,m)
        return Mod(res * res,m)
    } else {
        return Mod(a * BinaryPower(a,b - 1,m),m)
    }
}


func Factor(n int) []int {
    factors := make([]int, 0,n)
    primes := PrimeGenerator(n)
    for _, i := range primes {
        if n % i == 0 {
            factors = append(factors, i)
        }
    }
    return factors
}

func Phi(n int) int {
    var primeproduct float64 = 1
    factors := Factor(n)
    for _,i := range factors {
        primeproduct *= (1 -1/float64(i))
    }
    return int(float64(n) * primeproduct)
}


func RandomPrime(floor int ,bound  int)int {
    var n int = 4
    for   !IsPrime(n)  {
     n = rand.Intn(bound)
        if n < floor {
            n = 4
           continue
        }
    }
    fmt.Println(IsPrime(n))
    return n
}


