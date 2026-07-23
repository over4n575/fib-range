package main

import "math/big"

// FibTerms returns up to count Fibonacci numbers beginning at F(0).
// When limit is non-nil, the sequence stops before the first value
// greater than limit.
func FibTerms(count int, limit *big.Int) []*big.Int {
	if count <= 0 {
		return nil
	}
	terms := make([]*big.Int, 0, count)
	a := big.NewInt(0)
	b := big.NewInt(1)
	for i := 0; i < count; i++ {
		if limit != nil && a.Cmp(limit) > 0 {
			break
		}
		terms = append(terms, new(big.Int).Set(a))
		next := new(big.Int).Add(a, b)
		a, b = b, next
	}
	return terms
}
