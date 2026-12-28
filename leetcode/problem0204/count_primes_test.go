package problem0204

import (
	"reflect"
	"testing"
)

func test(t *testing.T, fn func(n int) int) {
	testCases := []struct {
		n    int
		want int
	}{
		{
			n:    10,
			want: 4,
		},
		{
			n:    0,
			want: 0,
		},
		{
			n:    1,
			want: 0,
		},
	}

	for caseIndex, testCase := range testCases {
		got := fn(testCase.n)

		if !reflect.DeepEqual(testCase.want, got) {
			t.Errorf("\ncase index: %d\nwant: %v\ngot : %v",
				caseIndex, testCase.want, got)
		}
	}
}

func TestCountPrimes(t *testing.T) {
	test(t, countPrimes)
}

func TestCountPrimes_eratosthenes_sieve(t *testing.T) {
	test(t, countPrimes_eratosthenes_sieve)
}

func TestCountPrimes_linear_sieve(t *testing.T) {
	test(t, countPrimes_linear_sieve)
}
