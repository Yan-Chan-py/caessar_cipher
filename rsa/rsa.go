package rsa

import (
	// "fmt"
	// "errors"
    "math"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/Yan-Chan-py/caessar_cipher/caessarcipher"
	"github.com/Yan-Chan-py/caessar_cipher/number_functions"
)

type RsaCipher struct {
    alphabet string
    prime1 int
    prime2 int
    d int
    e int
    n  int
    phi int
    blocksize int

}

func NewRsaCipher (p int, q int, alphabet string, e int) (*RsaCipher,error) {
    if !(number_functions.IsPrime(p) && number_functions.IsPrime(q)) {
        return nil ,  errors.New("not valid parameters")
    }

    phi := (p - 1)*(q - 1)
    n := p * q

    if  gcd,_,_ := number_functions.Gcd(e,phi); e !=0 && gcd != 1 {
        return nil, errors.New("open key not valid")
    }
    if e == 0 {
        e = number_functions.RandomPrime(p, phi)
    }
    d := number_functions.ModuloInverse(e,phi)
    blockSIze := int(math.Log10(float64(n)))
    fmt.Printf("p:%d\nq:%d\nsecret key:%d\npublic key:%d\n,n:%d\nphi:%d\nmax block size:%d\n",p,q,d,e,n,phi,blockSIze)
    return  &RsaCipher {
        alphabet: alphabet,
        prime1: p,
        prime2: q,
        d: d,
        e: e,
        n: n,
        phi: phi,
        blocksize: blockSIze,

    },nil


    
}

func (r *RsaCipher) Splittext(m string, k int) Rsablocks {
	// FIX 1: Handle invalid block size k.
	// Block size must be positive.
	if k <= 0 {
		// Return empty blocks. Alternatively, you could return an error.
		// e.g., return nil, fmt.Errorf("block size k must be positive, got %d", k)
		// For this fix, we'll stick to returning empty blocks to match potential expectations
		// of not changing the function signature for error returns.
		return make(Rsablocks, 0)
	}

	initialRunes := []rune(m)
	numInitialRunes := len(initialRunes)

	paddingNeeded := 0
	// FIX 2: Calculate padding based on the number of runes, not bytes.
	// The original code used len(m) % k which is byte-based. If m contains
	// multi-byte characters, this would lead to incorrect padding if k
	// is intended as a rune count.
	if remainder := numInitialRunes % k; remainder != 0 {
		paddingNeeded = k - remainder
	}

	// Create the final rune slice with original runes and padding.
	// This is more efficient than repeated string concatenation (m += "#").
	finalRunes := make([]rune, numInitialRunes+paddingNeeded)
	copy(finalRunes, initialRunes) // Copy original content

	// Add padding runes.
	// NOTE on padding character: Using '#' is simple. For cryptographic applications,
	// a more robust padding scheme (e.g., PKCS#7) is highly recommended.
	// PKCS#7 ensures that the padding can be unambiguously removed and avoids
	// issues if the padding character itself is part of the original message.
	paddingRune := '#'
	for i := numInitialRunes; i < len(finalRunes); i++ {
		finalRunes[i] = paddingRune
	}

	numFinalRunes := len(finalRunes)
	var blocks Rsablocks

	if numFinalRunes == 0 {
		// If the original string was empty and k > 0, numFinalRunes will be 0.
		blocks = make(Rsablocks, 0)
	} else {
		// Pre-allocate capacity for the blocks slice for efficiency.
		// numFinalRunes is guaranteed to be a multiple of k here (or 0).
		blocks = make(Rsablocks, 0, numFinalRunes/k)
	}

	// FIX 3: Loop condition and slicing are now consistently based on rune counts.
	// The loop iterates up to numFinalRunes. Since numFinalRunes is a multiple of k,
	// i + k will always be a valid end index for slicing.
	for i := 0; i < numFinalRunes; i += k {
		end := i + k
		// The original code had 'if end >= len(m) { end = len(m) }'.
		// After correct rune-based padding, len(finalRunes) is a multiple of k.
		// So, 'end' (which is i + k) will not exceed len(finalRunes)
		// and will be exactly len(finalRunes) for the last block.
		// Thus, the explicit check is no longer strictly necessary here.
		chunk := finalRunes[i:end]
		blocks = append(blocks, chunk)
	}

	return blocks
}

func(rsa *RsaCipher) encodeChunk(r Rsablocks) []int {
	var s string
	alphabetRunes := []rune(ALPHABET_EN)
	block := make([]int, 0, len(r))
	for _, c := range r {
		for _, l := range c {
			s += strconv.Itoa(caessarcipher.RuneIndex(alphabetRunes, l)+10)
		}
		chunk, _ := strconv.Atoi(s)
		block = append(block, chunk)
		s = ""

	}
	return block

}

func (rsa *RsaCipher) EncodeRsa(m string, k int) []int {
    splitMessage := rsa.Splittext(m,k)
    encodedBlocks := rsa.encodeChunk(splitMessage)
    fmt.Printf("splited message:%v\nencoded message:%v\n",splitMessage,encodedBlocks)


	encrypedblocks := make([]int, 0, len(encodedBlocks))
	for _, m := range encodedBlocks {
		block := number_functions.BinaryPower(m, rsa.e, rsa.n)
		encrypedblocks = append(encrypedblocks, block)
	}
	return encrypedblocks
}

func (rsa *RsaCipher)DecodeRsa(c []int, ) []int {
	blocks := make([]int, 0, len(c))

	for _, i := range c {
		decryptedBlock := number_functions.BinaryPower(i, rsa.d, rsa.n)
		blocks = append(blocks, decryptedBlock)

	}
	return blocks

}

func JoinChunks(chunks []int, k int) string {
	// alphabetRunes := [Rsablocks(ALPHABET_EN)
	decryptedMessage := make([]string, 0, len(chunks))
	for _, i := range chunks {      
		stringChunk := strconv.Itoa(i)
		fmt.Println(stringChunk)

		decryptedMessage = append(decryptedMessage, decodeMessage(stringChunk, k))
	}
	text := strings.Join(decryptedMessage, "")
	fmt.Println(text)

	return text
}

func decodeMessage(s string, k int) string {
	alphabetRunes := []rune(ALPHABET_EN)
	var message []string
	for i := 0; i < len(s); i += k {
		end := i + k
		if end > len(s) {
			end = len(s)
		}
		chunk := string(s[i:end])
		position, _ := strconv.ParseInt(chunk,10,64)
		letter := string(alphabetRunes[number_functions.Mod(int(position)-10, len(ALPHABET_EN))])
		message = append(message, letter)

	}
	fmt.Println(message)
	text := strings.Join(message, "")
	return text

}

