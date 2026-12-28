package problem0204

func countPrimes(n int) int {
	isPrime := func(num int) bool {
		for x := 2; x*x <= num; x++ {
			if num%x == 0 {
				return false
			}
		}
		return true
	}
	ans := 0
	for num := 2; num < n; num++ {
		if isPrime(num) {
			ans++
		}
	}
	return ans
}

func countPrimes_eratosthenes_sieve(n int) int {
	isPrime := make([]bool, n)
	for num := 2; num < n; num++ {
		isPrime[num] = true
	}
	ans := 0
	for num := 2; num < n; num++ {
		if isPrime[num] {
			ans++
			for prod := num * num; prod < n; prod = prod + num {
				isPrime[prod] = false
			}
		}
	}
	return ans
}

func countPrimes_linear_sieve(n int) int {
	primes := []int{}
	isPrime := make([]bool, n)
	for num := 2; num < n; num++ {
		isPrime[num] = true
	}
	for num := 2; num < n; num++ {
		if isPrime[num] {
			primes = append(primes, num)
		}
		for _, prime := range primes {
			if prod := num * prime; prod >= n {
				break
			} else {
				isPrime[prod] = false
				if num%prime == 0 {
					break
				}
			}
		}
	}
	return len(primes)
}
