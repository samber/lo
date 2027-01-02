// Package xmath provides numeric helpers shared by collection implementations.
package xmath

import "github.com/samber/lo/internal/constraints"

// DivideByInt divides a number by a positive count without narrowing the count.
func DivideByInt[T constraints.Integer | constraints.Float](value T, count int) T {
	// Integer division truncates 1/2 to zero, including for named integer types.
	if T(1)/T(2) == 0 {
		if value < 0 {
			return T(int64(value) / int64(count))
		}
		return T(uint64(value) / uint64(count))
	}
	return value / T(count)
}
