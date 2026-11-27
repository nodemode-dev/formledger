package money

import (
	"errors"
	"math/bits"
	"sort"
)

var ErrWeights = errors.New("money: allocation weights must be non-negative with a positive sum")

func (a Amount) Allocate(weights []int64) ([]Amount, error) {
	parts, err := Allocate(a.Minor, weights)
	if err != nil {
		return nil, err
	}
	out := make([]Amount, len(parts))
	for i, p := range parts {
		out[i] = Amount{Minor: p, Currency: a.Currency}
	}
	return out, nil
}

func Allocate(total int64, weights []int64) ([]int64, error) {
	if len(weights) == 0 {
		return nil, ErrWeights
	}
	var sum uint64
	for _, w := range weights {
		if w < 0 {
			return nil, ErrWeights
		}
		next := sum + uint64(w)
		if next < sum || next > 1<<63-1 {
			return nil, ErrOverflow
		}
		sum = next
	}
	if sum == 0 {
		return nil, ErrWeights
	}
	neg := total < 0
	mag := magnitude(total)
	parts := make([]uint64, len(weights))
	rems := make([]uint64, len(weights))
	var given uint64
	for i, w := range weights {
		hi, lo := bits.Mul64(mag, uint64(w))
		parts[i], rems[i] = bits.Div64(hi, lo, sum)
		given += parts[i]
	}
	order := make([]int, len(weights))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return rems[order[a]] > rems[order[b]] })
	for k := uint64(0); k < mag-given; k++ {
		parts[order[k]]++
	}
	out := make([]int64, len(weights))
	for i, p := range parts {
		if neg {
			out[i] = -int64(p-1) - 1
		} else {
			out[i] = int64(p)
		}
	}
	return out, nil
}
