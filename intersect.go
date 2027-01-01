package lo

import "unsafe"

// Contains returns true if an element is present in a collection.
// Play: https://go.dev/play/p/W1EvyqY6t9j
func Contains[T comparable](collection []T, element T) bool {
	for i := range collection {
		if collection[i] == element {
			return true
		}
	}

	return false
}

// ContainsBy returns true if predicate function return true.
// Play: https://go.dev/play/p/W1EvyqY6t9j
func ContainsBy[T any](collection []T, predicate func(item T) bool) bool {
	for i := range collection {
		if predicate(collection[i]) {
			return true
		}
	}

	return false
}

// everySmallSubset is the max subset size for which scanning the collection
// directly (Contains-style) beats building a hash-set: for a handful of
// subset items, the map allocation and hashing over the (often much larger)
// collection costs more than a few linear scans, and Every previously built
// that map from the wrong (large) side regardless of subset size.
const everySmallSubset = 8

// Every returns true if all elements of a subset are contained in a collection or if the subset is empty.
// Play: https://go.dev/play/p/W1EvyqY6t9j
func Every[T comparable](collection, subset []T) bool {
	if len(subset) == 0 {
		return true
	}

	if len(subset) <= everySmallSubset {
		return everySmall(collection, subset)
	}
	return everyLarge(collection, subset)
}

// everyLarge builds a hash-set of collection, best when subset is large.
func everyLarge[T comparable](collection, subset []T) bool {
	seen := Keyify(collection)

	for _, item := range subset {
		if _, ok := seen[item]; !ok {
			return false
		}
	}

	return true
}

// everySmall scans collection directly, allocation-free for a small subset.
func everySmall[T comparable](collection, subset []T) bool {
	for _, item := range subset {
		if !Contains(collection, item) {
			return false
		}
	}

	return true
}

// EveryBy returns true if the predicate returns true for all elements in the collection or if the collection is empty.
// Play: https://go.dev/play/p/dn1-vhHsq9x
func EveryBy[T any](collection []T, predicate func(item T) bool) bool {
	for i := range collection {
		if !predicate(collection[i]) {
			return false
		}
	}

	return true
}

// someSmallSubset limits the number of direct comparisons per collection item.
const someSmallSubset = 4

// Some returns true if at least 1 element of a subset is contained in a collection.
// If the subset is empty Some returns false.
// Play: https://go.dev/play/p/Lj4ceFkeT9V
func Some[T comparable](collection, subset []T) bool {
	if len(subset) == 0 || len(collection) == 0 {
		return false
	}

	// Scan only keys that fit in one machine word. Comparing larger values
	// or strings with long common prefixes repeatedly can cost more than hashing.
	if len(subset) <= someSmallSubset && unsafe.Sizeof(subset[0]) <= unsafe.Sizeof(uintptr(0)) {
		return someSmall(collection, subset)
	}
	return someLarge(collection, subset)
}

// someLarge builds a hash-set for larger subsets or keys.
func someLarge[T comparable](collection, subset []T) bool {
	seen := Keyify(subset)
	for i := range collection {
		if _, ok := seen[collection[i]]; ok {
			return true
		}
	}

	return false
}

// someSmall scans without building a hash-set for a small subset.
// A single-element subset uses a direct Contains scan over collection;
// multi-element subsets iterate collection on the outer loop so an early match
// stops immediately instead of scanning all of collection per missing item.
func someSmall[T comparable](collection, subset []T) bool {
	if len(subset) == 1 {
		return Contains(collection, subset[0])
	}

	for i := range collection {
		if Contains(subset, collection[i]) {
			return true
		}
	}

	return false
}

// SomeBy returns true if the predicate returns true for any of the elements in the collection.
// If the collection is empty SomeBy returns false.
// Play: https://go.dev/play/p/DXF-TORBudx
func SomeBy[T any](collection []T, predicate func(item T) bool) bool {
	for i := range collection {
		if predicate(collection[i]) {
			return true
		}
	}

	return false
}

// None returns true if no element of a subset is contained in a collection or if the subset is empty.
// Play: https://go.dev/play/p/fye7JsmxzPV
func None[T comparable](collection, subset []T) bool {
	return !Some(collection, subset)
}

// NoneBy returns true if the predicate returns true for none of the elements in the collection or if the collection is empty.
// Play: https://go.dev/play/p/O64WZ32H58S
func NoneBy[T any](collection []T, predicate func(item T) bool) bool {
	for i := range collection {
		if predicate(collection[i]) {
			return false
		}
	}

	return true
}

// intersectSmallProduct bounds the product len(lists[0])*len(lists[1]) below
// which the common two-list case uses a linear scan instead of building a hash
// map. For tiny inputs the map's allocation and hashing overhead dominates, so
// an O(n*m) scan (deduping against the already-built result) is cheaper. Above
// the bound the quadratic scan grows faster than the map's O(n+m), so we fall
// back to the map-based implementation.
const intersectSmallProduct = 64

// Intersect returns the intersection between collections.
// Play: https://go.dev/play/p/uuElL9X9e58
func Intersect[T comparable, Slice ~[]T](lists ...Slice) Slice {
	if len(lists) == 0 {
		return Slice{}
	}

	if len(lists) == 2 && len(lists[0])*len(lists[1]) <= intersectSmallProduct {
		return intersectSmall[T, Slice](lists[0], lists[1])
	}

	return intersectLarge[T, Slice](lists...)
}

// intersectSmall computes the two-list intersection without a map: it emits
// elements of a (in order) that appear in b, deduping by scanning the result
// already built. Equality uses == to match the map-based path (including NaN,
// which never compares equal and is therefore never emitted by either path).
func intersectSmall[T comparable, Slice ~[]T](a, b Slice) Slice {
	result := make(Slice, 0)

	for _, item := range a {
		found := false
		for j := range b {
			if b[j] == item {
				found = true
				break
			}
		}
		if !found {
			continue
		}

		dup := false
		for k := range result {
			if result[k] == item {
				dup = true
				break
			}
		}
		if !dup {
			result = append(result, item)
		}
	}

	return result
}

func intersectLarge[T comparable, Slice ~[]T](lists ...Slice) Slice {
	last := lists[len(lists)-1]

	seen := make(map[T]bool, len(last))

	for _, item := range last {
		seen[item] = false
	}

	for i := len(lists) - 2; i > 0 && len(seen) != 0; i-- {
		for _, item := range lists[i] {
			if _, ok := seen[item]; ok {
				seen[item] = true
			}
		}

		for k, v := range seen {
			if v {
				seen[k] = false
			} else {
				delete(seen, k)
			}
		}
	}

	result := make(Slice, 0, len(seen))

	for _, item := range lists[0] {
		if _, ok := seen[item]; ok {
			result = append(result, item)
			delete(seen, item)
		}
	}

	return result
}

// IntersectBy returns the intersection between two collections using a custom key selector function.
// Play: https://go.dev/play/p/uWF8y2-zmtf
func IntersectBy[T any, K comparable, Slice ~[]T](transform func(T) K, lists ...Slice) Slice {
	if len(lists) == 0 {
		return Slice{}
	}

	last := lists[len(lists)-1]

	seen := make(map[K]bool, len(last))

	for _, item := range last {
		k := transform(item)
		seen[k] = false
	}

	for i := len(lists) - 2; i > 0 && len(seen) != 0; i-- {
		for _, item := range lists[i] {
			k := transform(item)
			if _, ok := seen[k]; ok {
				seen[k] = true
			}
		}

		for k, v := range seen {
			if v {
				seen[k] = false
			} else {
				delete(seen, k)
			}
		}
	}

	result := make(Slice, 0, len(seen))

	for _, item := range lists[0] {
		k := transform(item)
		if _, ok := seen[k]; ok {
			result = append(result, item)
			delete(seen, k)
		}
	}

	return result
}

// differenceSmallThreshold is the per-side length below which Difference uses a
// nested allocation-free scan instead of building two Keyify maps: for tiny
// inputs the map hashing + heap allocation overhead dominates the O(n*m) scan.
const differenceSmallThreshold = 8

// Difference returns the difference between two collections.
// The first value is the collection of elements absent from list2.
// The second value is the collection of elements absent from list1.
// Play: https://go.dev/play/p/pKE-JgzqRpz
func Difference[T comparable, Slice ~[]T](list1, list2 Slice) (Slice, Slice) {
	// Below the threshold an allocation-free nested O(n*m) scan is cheaper; above
	// it the map lookups (O(n+m)) win.
	if len(list1) <= differenceSmallThreshold && len(list2) <= differenceSmallThreshold {
		return differenceSmall(list1, list2)
	}
	return differenceLarge(list1, list2)
}

func differenceLarge[T comparable, Slice ~[]T](list1, list2 Slice) (Slice, Slice) {
	left := make(Slice, 0, len(list1))
	right := make(Slice, 0, len(list2))

	seenLeft := Keyify(list1)
	seenRight := Keyify(list2)

	for i := range list1 {
		if _, ok := seenRight[list1[i]]; !ok {
			left = append(left, list1[i])
		}
	}

	for i := range list2 {
		if _, ok := seenLeft[list2[i]]; !ok {
			right = append(right, list2[i])
		}
	}

	return left, right
}

func differenceSmall[T comparable, Slice ~[]T](list1, list2 Slice) (Slice, Slice) {
	left := make(Slice, 0, len(list1))
	right := make(Slice, 0, len(list2))

	// Same == equality as the map path: an element is kept only when no equal
	// element exists in the other list (NaN never matches, mirroring map keys).
	for i := range list1 {
		found := false
		for j := range list2 {
			if list1[i] == list2[j] {
				found = true
				break
			}
		}
		if !found {
			left = append(left, list1[i])
		}
	}

	for i := range list2 {
		found := false
		for j := range list1 {
			if list2[i] == list1[j] {
				found = true
				break
			}
		}
		if !found {
			right = append(right, list2[i])
		}
	}

	return left, right
}

// unionSmallThreshold is the max total element count for which deduping by scanning the
// already-built result beats maintaining a seen-set: the result slice is allocated either
// way, so below this size the seen-map is pure overhead.
const unionSmallThreshold = 8

// Union returns all distinct elements from given collections.
// result returns will not change the order of elements relatively.
// Play: https://go.dev/play/p/-hsqZNTH0ej
func Union[T comparable, Slice ~[]T](lists ...Slice) Slice {
	var capLen int

	for _, list := range lists {
		capLen += len(list)
	}

	if capLen <= unionSmallThreshold {
		return unionSmall(lists, capLen)
	}
	return unionLarge(lists, capLen)
}

// unionLarge dedups using a seen-set, best for a large total element count.
func unionLarge[T comparable, Slice ~[]T](lists []Slice, capLen int) Slice {
	result := make(Slice, 0, capLen)
	seen := make(map[T]struct{}, capLen)

	for i := range lists {
		for j := range lists[i] {
			if _, ok := seen[lists[i][j]]; !ok {
				seen[lists[i][j]] = struct{}{}
				result = append(result, lists[i][j])
			}
		}
	}

	return result
}

// unionSmall dedups by scanning the already-built result; for a small total element count
// this avoids allocating/maintaining a seen-set.
func unionSmall[T comparable, Slice ~[]T](lists []Slice, capLen int) Slice {
	result := make(Slice, 0, capLen)

	for i := range lists {
		for j := range lists[i] {
			if !Contains([]T(result), lists[i][j]) {
				result = append(result, lists[i][j])
			}
		}
	}

	return result
}

// UnionBy is like Union except that it accepts an iteratee which is invoked for each element of each collection
// to generate the criterion by which uniqueness is computed.
// Result values are chosen from the first collection in which the value occurs.
func UnionBy[T any, V comparable, Slice ~[]T](iteratee func(item T) V, lists ...Slice) Slice {
	var capLen int

	for _, list := range lists {
		capLen += len(list)
	}

	result := make(Slice, 0, capLen)
	seen := make(map[V]struct{}, capLen)

	for i := range lists {
		for j := range lists[i] {
			value := iteratee(lists[i][j])
			if _, ok := seen[value]; !ok {
				seen[value] = struct{}{}
				result = append(result, lists[i][j])
			}
		}
	}

	return result
}

// UnionByErr is like UnionBy except that it accepts an iteratee which can return an error.
// It returns the first error returned by the iteratee.
func UnionByErr[T any, V comparable, Slice ~[]T](iteratee func(item T) (V, error), lists ...Slice) (Slice, error) {
	var capLen int

	for _, list := range lists {
		capLen += len(list)
	}

	result := make(Slice, 0, capLen)
	seen := make(map[V]struct{}, capLen)

	for i := range lists {
		for j := range lists[i] {
			value, err := iteratee(lists[i][j])
			if err != nil {
				return nil, err
			}
			if _, ok := seen[value]; !ok {
				seen[value] = struct{}{}
				result = append(result, lists[i][j])
			}
		}
	}

	return result, nil
}

// withoutSmallExcludeThreshold is the max exclude size for which a linear scan beats
// building a hash-set: variadic Without(By) calls overwhelmingly pass 1-4 values, and for
// that size Keyify's map allocation + hashing costs more than a handful of == comparisons.
const withoutSmallExcludeThreshold = 4

// Without returns a slice excluding all given values.
// Play: https://go.dev/play/p/PcAVtYJsEsS
func Without[T comparable, Slice ~[]T](collection Slice, exclude ...T) Slice {
	if len(exclude) <= withoutSmallExcludeThreshold {
		return withoutSmall(collection, exclude)
	}
	return withoutLarge(collection, exclude)
}

// withoutLarge excludes values using a hash-set, best for a large exclude list.
func withoutLarge[T comparable, Slice ~[]T](collection Slice, exclude []T) Slice {
	excludeMap := Keyify(exclude)

	result := make(Slice, 0, len(collection))
	for i := range collection {
		if _, ok := excludeMap[collection[i]]; !ok {
			result = append(result, collection[i])
		}
	}
	return result
}

// withoutSmall excludes values with a linear scan, allocation-free for a small exclude list.
func withoutSmall[T comparable, Slice ~[]T](collection Slice, exclude []T) Slice {
	result := make(Slice, 0, len(collection))
	for i := range collection {
		if !Contains(exclude, collection[i]) {
			result = append(result, collection[i])
		}
	}
	return result
}

// WithoutBy filters a slice by excluding elements whose extracted keys match any in the exclude list.
// Returns a new slice containing only the elements whose keys are not in the exclude list.
// Play: https://go.dev/play/p/VgWJOF01NbJ
func WithoutBy[T any, K comparable, Slice ~[]T](collection Slice, iteratee func(item T) K, exclude ...K) Slice {
	if len(exclude) <= withoutSmallExcludeThreshold {
		return withoutBySmall(collection, iteratee, exclude)
	}
	return withoutByLarge(collection, iteratee, exclude)
}

// withoutByLarge excludes values using a hash-set, best for a large exclude list.
func withoutByLarge[T any, K comparable, Slice ~[]T](collection Slice, iteratee func(item T) K, exclude []K) Slice {
	excludeMap := Keyify(exclude)

	result := make(Slice, 0, len(collection))
	for _, item := range collection {
		if _, ok := excludeMap[iteratee(item)]; !ok {
			result = append(result, item)
		}
	}
	return result
}

// withoutBySmall excludes values with a linear scan, allocation-free for a small exclude list.
func withoutBySmall[T any, K comparable, Slice ~[]T](collection Slice, iteratee func(item T) K, exclude []K) Slice {
	result := make(Slice, 0, len(collection))
	for _, item := range collection {
		if !Contains(exclude, iteratee(item)) {
			result = append(result, item)
		}
	}
	return result
}

// WithoutByErr filters a slice by excluding elements whose extracted keys match any in the exclude list.
// It returns the first error returned by the iteratee.
func WithoutByErr[T any, K comparable, Slice ~[]T](collection Slice, iteratee func(item T) (K, error), exclude ...K) (Slice, error) {
	excludeMap := Keyify(exclude)

	result := make(Slice, 0, len(collection))
	for _, item := range collection {
		key, err := iteratee(item)
		if err != nil {
			return nil, err
		}
		if _, ok := excludeMap[key]; !ok {
			result = append(result, item)
		}
	}
	return result, nil
}

// WithoutEmpty returns a slice excluding zero values.
//
// Deprecated: Use lo.Compact instead.
// Play: https://go.dev/play/p/iZvYJWuniJm
func WithoutEmpty[T comparable, Slice ~[]T](collection Slice) Slice {
	return Compact(collection)
}

// WithoutNth returns a slice excluding the nth value.
// Play: https://go.dev/play/p/5g3F9R2H1xL
func WithoutNth[T any, Slice ~[]T](collection Slice, nths ...int) Slice {
	toRemove := Keyify(nths)

	result := make(Slice, 0, len(collection))
	for i := range collection {
		if _, ok := toRemove[i]; !ok {
			result = append(result, collection[i])
		}
	}

	return result
}

// ElementsMatch returns true if lists contain the same set of elements (including empty set).
// If there are duplicate elements, the number of occurrences in each list should match.
// The order of elements is not checked.
// Play: https://go.dev/play/p/XWSEM4Ic_t0
func ElementsMatch[T comparable, Slice ~[]T](list1, list2 Slice) bool {
	return ElementsMatchBy(list1, list2, func(item T) T { return item })
}

// ElementsMatchBy returns true if lists contain the same set of elements' keys (including empty set).
// If there are duplicate keys, the number of occurrences in each list should match.
// The order of elements is not checked.
// Play: https://go.dev/play/p/XWSEM4Ic_t0
func ElementsMatchBy[T any, K comparable](list1, list2 []T, iteratee func(item T) K) bool {
	if len(list1) != len(list2) {
		return false
	}

	if len(list1) == 0 {
		return true
	}

	counters := make(map[K]int, len(list1))

	for _, el := range list1 {
		counters[iteratee(el)]++
	}

	for _, el := range list2 {
		counters[iteratee(el)]--
	}

	for _, count := range counters {
		if count != 0 {
			return false
		}
	}

	return true
}
