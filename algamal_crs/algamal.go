package algamal_crs
import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// PublicKey містить публічну частину ключа Ель-Гамаля.
type PublicKey struct {
	P *big.Int // Простий модуль
	G *big.Int // Генератор (твірний елемент)
	Y *big.Int // g^x mod p
}

// PrivateKey містить приватну частину ключа Ель-Гамаля.
type PrivateKey struct {
	X *big.Int // Приватний ключ
}

// Глобальні константи для чистіших обчислень з big.Int
var BigZero = big.NewInt(0)
var BigOne = big.NewInt(1)
var BigTwo = big.NewInt(2)

// primeFactors повертає різні прості дільники числа n.
func primeFactors(n *big.Int) []*big.Int {
	factorsMap := make(map[string]*big.Int)
	num := new(big.Int).Set(n)
	d := new(big.Int).Set(BigTwo)

	// Квадратний корінь з n для оптимізації
	sqrtN := new(big.Int).Sqrt(num)

	// Обробка дільника 2
	if new(big.Int).Mod(num, BigTwo).Cmp(BigZero) == 0 {
		factorsMap[BigTwo.String()] = new(big.Int).Set(BigTwo)
		for new(big.Int).Mod(num, BigTwo).Cmp(BigZero) == 0 {
			num.Div(num, BigTwo)
		}
		sqrtN = new(big.Int).Sqrt(num) // Оновити sqrtN, оскільки num змінився
	}

	// Обробка непарних дільників, починаючи з 3
	d.SetInt64(3)
	for d.Cmp(sqrtN) <= 0 {
		if new(big.Int).Mod(num, d).Cmp(BigZero) == 0 {
			factorsMap[d.String()] = new(big.Int).Set(d)
			for new(big.Int).Mod(num, d).Cmp(BigZero) == 0 {
				num.Div(num, d)
			}
			sqrtN = new(big.Int).Sqrt(num) // Оновити sqrtN
		}
		d.Add(d, BigTwo) // Перевірити наступне непарне число
	}

	// Якщо num залишився більшим за 1, він є простим дільником
	if num.Cmp(BigOne) > 0 {
		factorsMap[num.String()] = new(big.Int).Set(num)
	}

	result := make([]*big.Int, 0, len(factorsMap))
	for _, f := range factorsMap {
		result = append(result, f)
	}
	return result
}

// findGenerator знаходить генератор g для групи Z_p*.
// p має бути простим числом.
// Це може бути повільно для дуже великих p.
func findGenerator(p *big.Int) (*big.Int, error) {
	if !p.ProbablyPrime(20) {
		return nil, fmt.Errorf("p має бути простим числом")
	}
	// Спеціальні випадки для малих простих p
	if p.Cmp(BigTwo) == 0 { // Для p=2, Z_2* = {1}, генератор g=1
		return new(big.Int).Set(BigOne), nil
	}
	if p.Cmp(big.NewInt(3)) == 0 { // Для p=3, Z_3* = {1,2}, генератор g=2
		return new(big.Int).Set(BigTwo), nil
	}

	phi := new(big.Int).Sub(p, BigOne) // phi(p) = p-1, оскільки p просте
	factors := primeFactors(phi)
	if len(factors) == 0 && phi.Cmp(BigOne) > 0 { // Якщо phi само є простим (крім phi=1)
		factors = append(factors, new(big.Int).Set(phi))
	}


	gCandidate := new(big.Int)
	pMinusOne := new(big.Int).Sub(p, BigOne)

	// Перебираємо кандидатів для g, починаючи з 2
	for gCandidate.Set(BigTwo); gCandidate.Cmp(pMinusOne) < 0; gCandidate.Add(gCandidate, BigOne) {
		isGenerator := true
		if len(factors) == 0 && phi.Cmp(BigOne) == 0 { // випадок p=2, phi=1
             // gCandidate=2, 2 < 1 is false. Loop won't run for p=2 here. Handled above.
        }

		for _, factor := range factors {
			if factor.Cmp(BigZero) == 0 { // Фактор не може бути нулем
				continue
			}
			exponent := new(big.Int).Div(phi, factor)
			result := new(big.Int).Exp(gCandidate, exponent, p)
			if result.Cmp(BigOne) == 0 {
				isGenerator = false
				break
			}
		}
		if isGenerator {
			return new(big.Int).Set(gCandidate), nil
		}
	}
	return nil, fmt.Errorf("не вдалося знайти генератор для p=%s", p.String())
}

// GenerateKeys створює нову пару публічного/приватного ключів Ель-Гамаля.
// bits - кількість біт для простого числа p.
func GenerateKeys(bits int) (*PublicKey, *PrivateKey, error) {
	if bits < 16 { // Для реальної криптографії значно більше, наприклад, 2048
		fmt.Println("Попередження: Використовується малий розмір біт для простого p. Це не безпечно для реальних застосувань.")
	}
	if bits < 3 && bits !=0 { // rand.Prime вимагає bits >= 2. Наш код для x, k вимагає p > 2.
		return nil, nil, fmt.Errorf("кількість біт має бути принаймні 3 для генерації ключів (щоб p > 2)")
	}


	var p, g *big.Int
	var err error

	maxAttempts := 10 // Кількість спроб згенерувати p та знайти g
	for attempt := 0; attempt < maxAttempts; attempt++ {
		// 1. Генеруємо просте число p
		pCandidate, primeErr := rand.Prime(rand.Reader, bits)
		if primeErr != nil {
			return nil, nil, fmt.Errorf("не вдалося згенерувати просте p: %w", primeErr)
		}
		// Переконуємося, що p > 2 для коректної генерації x та k
		if pCandidate.Cmp(BigTwo) <= 0 {
		    if attempt < maxAttempts-1 {
		        fmt.Printf("Згенеровано p=%s, що занадто мале. Спроба %d/%d...\n", pCandidate.String(), attempt+1, maxAttempts)
		        continue
		    } else {
		        return nil, nil, fmt.Errorf("не вдалося згенерувати p > 2 після %d спроб", maxAttempts)
		    }
		}
		p = pCandidate

		// 2. Знаходимо генератор g для Z_p*
		g, err = findGenerator(p)
		if err == nil {
			break // Знайдено p та g
		}
		if attempt == maxAttempts-1 {
			return nil, nil, fmt.Errorf("не вдалося знайти генератор після %d спроб для p до %d біт: %w", maxAttempts, bits, err)
		}
		fmt.Printf("Не вдалося знайти генератор для p=%s (спроба %d/%d). Повторна генерація p...\n", p.String(), attempt+1, maxAttempts)
	}

	// 3. Генеруємо приватний ключ x: 1 <= x < p-1 (тобто x в [1, p-2])
	// xLimit = p-2. rand.Int генерує в [0, xLimit-1].
	xLimitForRand := new(big.Int).Sub(p, BigTwo) // p-2
	if xLimitForRand.Cmp(BigOne) < 0 { // Якщо p-2 < 1 (тобто p < 3, що вже відфільтровано)
		return nil, nil, fmt.Errorf("просте p=%s занадто мале для генерації приватного ключа", p.String())
	}

	x, err := rand.Int(rand.Reader, xLimitForRand) // x_rand в [0, p-3]
	if err != nil {
		return nil, nil, fmt.Errorf("не вдалося згенерувати приватний ключ x: %w", err)
	}
	x.Add(x, BigOne) // x в [1, p-2]

	// 4. Обчислюємо публічний ключ y = g^x mod p
	y := new(big.Int).Exp(g, x, p)

	pubKey := &PublicKey{P: p, G: g, Y: y}
	privKey := &PrivateKey{X: x}

	return pubKey, privKey, nil
}

// Encrypt шифрує повідомлення M за допомогою публічного ключа.
// M має бути < p.
func Encrypt(pubKey *PublicKey, message *big.Int) (a, b *big.Int, err error) {
	if message.Cmp(pubKey.P) >= 0 || message.Cmp(BigZero) < 0 {
		return nil, nil, fmt.Errorf("повідомлення M має бути 0 <= M < p (M=%s, p=%s)", message.String(), pubKey.P.String())
	}

	// 1. Обираємо випадкове k: 1 <= k < p-1 (тобто k в [1, p-2])
	kLimitForRand := new(big.Int).Sub(pubKey.P, BigTwo) // p-2
	if kLimitForRand.Cmp(BigOne) < 0 { // Якщо p-2 < 1 (тобто p < 3)
		 return nil, nil, fmt.Errorf("просте p=%s у публічному ключі занадто мале для генерації ефемерного ключа", pubKey.P.String())
	}

	k, err := rand.Int(rand.Reader, kLimitForRand) // k_rand в [0, p-3]
	if err != nil {
		return nil, nil, fmt.Errorf("не вдалося згенерувати ефемерний ключ k: %w", err)
	}
	k.Add(k, BigOne) // k в [1, p-2]

	// 2. Обчислюємо a = g^k mod p
	a = new(big.Int).Exp(pubKey.G, k, pubKey.P)

	// 3. Обчислюємо b = (M * y^k) mod p
	yk := new(big.Int).Exp(pubKey.Y, k, pubKey.P)
	b = new(big.Int).Mul(message, yk)
	b.Mod(b, pubKey.P)

	return a, b, nil
}

// Decrypt дешифрує шифротекст (a, b) за допомогою приватного ключа.
func Decrypt(privKey *PrivateKey, pubKey *PublicKey, a, b *big.Int) (*big.Int, error) {
	// Перевірка, чи a знаходиться в правильному діапазоні (1 <= a < p)
	if a.Cmp(BigOne) < 0 || a.Cmp(pubKey.P) >= 0 {
		// a=0 неможливо, якщо g!=0, p просте. a=g^k mod p.
		// Але для безпеки можна додати перевірку.
		// return nil, fmt.Errorf("компонент шифротексту 'a' (%s) недійсний для p=%s", a.String(), pubKey.P.String())
	}


	// 1. Обчислюємо s = a^x mod p
	s := new(big.Int).Exp(a, privKey.X, pubKey.P)

	// 2. Обчислюємо s_inv = s^(-1) mod p
	sInv := new(big.Int).ModInverse(s, pubKey.P)
	if sInv == nil {
		// Це може статися, якщо s=0 або НСД(s, p) != 1.
		// Оскільки p просте, НСД(s,p) != 1 означає, що s ділиться на p, тобто s=0 mod p.
		// s = (g^k)^x mod p. Якщо g != 0, то s != 0.
		return nil, fmt.Errorf("не вдалося обчислити обернений за модулем елемент для s. s=%s, p=%s", s.String(), pubKey.P.String())
	}

	// 3. Обчислюємо M = (b * s_inv) mod p
	decryptedMessage := new(big.Int).Mul(b, sInv)
	decryptedMessage.Mod(decryptedMessage, pubKey.P)

	return decryptedMessage, nil
}


