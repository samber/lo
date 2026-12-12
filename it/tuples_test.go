//go:build go1.23

package it

import (
	"iter"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/samber/lo"
)

func TestZip(t *testing.T) {
	t.Parallel()

	t.Run("2 sequences", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := Zip2(
			values("a", "b"),
			values(1, 2),
		)

		assertSeqSupportBreak(t, r)

		is.Equal([]lo.Tuple2[string, int]{
			{A: "a", B: 1},
			{A: "b", B: 2},
		}, slices.Collect(r))
	})

	t.Run("3 sequences", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := Zip3(
			values("a", "b", "c"),
			values(1, 2, 3),
			values(4, 5, 6),
		)

		assertSeqSupportBreak(t, r)

		is.Equal([]lo.Tuple3[string, int, int]{
			{A: "a", B: 1, C: 4},
			{A: "b", B: 2, C: 5},
			{A: "c", B: 3, C: 6},
		}, slices.Collect(r))
	})

	t.Run("4 sequences", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := Zip4(
			values("a", "b", "c", "d"),
			values(1, 2, 3, 4),
			values(5, 6, 7, 8),
			values(true, true, true, true),
		)

		assertSeqSupportBreak(t, r)

		is.Equal([]lo.Tuple4[string, int, int, bool]{
			{A: "a", B: 1, C: 5, D: true},
			{A: "b", B: 2, C: 6, D: true},
			{A: "c", B: 3, C: 7, D: true},
			{A: "d", B: 4, C: 8, D: true},
		}, slices.Collect(r))
	})

	t.Run("5 sequences", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := Zip5(
			values("a", "b", "c", "d", "e"),
			values(1, 2, 3, 4, 5),
			values(6, 7, 8, 9, 10),
			values(true, true, true, true, true),
			values[float32](0.1, 0.2, 0.3, 0.4, 0.5),
		)

		assertSeqSupportBreak(t, r)

		is.Equal([]lo.Tuple5[string, int, int, bool, float32]{
			{A: "a", B: 1, C: 6, D: true, E: 0.1},
			{A: "b", B: 2, C: 7, D: true, E: 0.2},
			{A: "c", B: 3, C: 8, D: true, E: 0.3},
			{A: "d", B: 4, C: 9, D: true, E: 0.4},
			{A: "e", B: 5, C: 10, D: true, E: 0.5},
		}, slices.Collect(r))
	})

	t.Run("6 sequences", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := Zip6(
			values("a", "b", "c", "d", "e", "f"),
			values(1, 2, 3, 4, 5, 6),
			values(7, 8, 9, 10, 11, 12),
			values(true, true, true, true, true, true),
			values[float32](0.1, 0.2, 0.3, 0.4, 0.5, 0.6),
			values(0.01, 0.02, 0.03, 0.04, 0.05, 0.06),
		)

		assertSeqSupportBreak(t, r)

		is.Equal([]lo.Tuple6[string, int, int, bool, float32, float64]{
			{A: "a", B: 1, C: 7, D: true, E: 0.1, F: 0.01},
			{A: "b", B: 2, C: 8, D: true, E: 0.2, F: 0.02},
			{A: "c", B: 3, C: 9, D: true, E: 0.3, F: 0.03},
			{A: "d", B: 4, C: 10, D: true, E: 0.4, F: 0.04},
			{A: "e", B: 5, C: 11, D: true, E: 0.5, F: 0.05},
			{A: "f", B: 6, C: 12, D: true, E: 0.6, F: 0.06},
		}, slices.Collect(r))
	})

	t.Run("7 sequences", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := Zip7(
			values("a", "b", "c", "d", "e", "f", "g"),
			values(1, 2, 3, 4, 5, 6, 7),
			values(8, 9, 10, 11, 12, 13, 14),
			values(true, true, true, true, true, true, true),
			values[float32](0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7),
			values(0.01, 0.02, 0.03, 0.04, 0.05, 0.06, 0.07),
			values[int8](1, 2, 3, 4, 5, 6, 7),
		)

		assertSeqSupportBreak(t, r)

		is.Equal([]lo.Tuple7[string, int, int, bool, float32, float64, int8]{
			{A: "a", B: 1, C: 8, D: true, E: 0.1, F: 0.01, G: 1},
			{A: "b", B: 2, C: 9, D: true, E: 0.2, F: 0.02, G: 2},
			{A: "c", B: 3, C: 10, D: true, E: 0.3, F: 0.03, G: 3},
			{A: "d", B: 4, C: 11, D: true, E: 0.4, F: 0.04, G: 4},
			{A: "e", B: 5, C: 12, D: true, E: 0.5, F: 0.05, G: 5},
			{A: "f", B: 6, C: 13, D: true, E: 0.6, F: 0.06, G: 6},
			{A: "g", B: 7, C: 14, D: true, E: 0.7, F: 0.07, G: 7},
		}, slices.Collect(r))
	})

	t.Run("8 sequences", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := Zip8(
			values("a", "b", "c", "d", "e", "f", "g", "h"),
			values(1, 2, 3, 4, 5, 6, 7, 8),
			values(9, 10, 11, 12, 13, 14, 15, 16),
			values(true, true, true, true, true, true, true, true),
			values[float32](0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8),
			values(0.01, 0.02, 0.03, 0.04, 0.05, 0.06, 0.07, 0.08),
			values[int8](1, 2, 3, 4, 5, 6, 7, 8),
			values[int16](1, 2, 3, 4, 5, 6, 7, 8),
		)

		assertSeqSupportBreak(t, r)

		is.Equal([]lo.Tuple8[string, int, int, bool, float32, float64, int8, int16]{
			{A: "a", B: 1, C: 9, D: true, E: 0.1, F: 0.01, G: 1, H: 1},
			{A: "b", B: 2, C: 10, D: true, E: 0.2, F: 0.02, G: 2, H: 2},
			{A: "c", B: 3, C: 11, D: true, E: 0.3, F: 0.03, G: 3, H: 3},
			{A: "d", B: 4, C: 12, D: true, E: 0.4, F: 0.04, G: 4, H: 4},
			{A: "e", B: 5, C: 13, D: true, E: 0.5, F: 0.05, G: 5, H: 5},
			{A: "f", B: 6, C: 14, D: true, E: 0.6, F: 0.06, G: 6, H: 6},
			{A: "g", B: 7, C: 15, D: true, E: 0.7, F: 0.07, G: 7, H: 7},
			{A: "h", B: 8, C: 16, D: true, E: 0.8, F: 0.08, G: 8, H: 8},
		}, slices.Collect(r))
	})

	t.Run("9 sequences", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := Zip9(
			values("a", "b", "c", "d", "e", "f", "g", "h", "i"),
			values(1, 2, 3, 4, 5, 6, 7, 8, 9),
			values(10, 11, 12, 13, 14, 15, 16, 17, 18),
			values(true, true, true, true, true, true, true, true, true),
			values[float32](0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9),
			values(0.01, 0.02, 0.03, 0.04, 0.05, 0.06, 0.07, 0.08, 0.09),
			values[int8](1, 2, 3, 4, 5, 6, 7, 8, 9),
			values[int16](1, 2, 3, 4, 5, 6, 7, 8, 9),
			values[int32](1, 2, 3, 4, 5, 6, 7, 8, 9),
		)

		assertSeqSupportBreak(t, r)

		is.Equal([]lo.Tuple9[string, int, int, bool, float32, float64, int8, int16, int32]{
			{A: "a", B: 1, C: 10, D: true, E: 0.1, F: 0.01, G: 1, H: 1, I: 1},
			{A: "b", B: 2, C: 11, D: true, E: 0.2, F: 0.02, G: 2, H: 2, I: 2},
			{A: "c", B: 3, C: 12, D: true, E: 0.3, F: 0.03, G: 3, H: 3, I: 3},
			{A: "d", B: 4, C: 13, D: true, E: 0.4, F: 0.04, G: 4, H: 4, I: 4},
			{A: "e", B: 5, C: 14, D: true, E: 0.5, F: 0.05, G: 5, H: 5, I: 5},
			{A: "f", B: 6, C: 15, D: true, E: 0.6, F: 0.06, G: 6, H: 6, I: 6},
			{A: "g", B: 7, C: 16, D: true, E: 0.7, F: 0.07, G: 7, H: 7, I: 7},
			{A: "h", B: 8, C: 17, D: true, E: 0.8, F: 0.08, G: 8, H: 8, I: 8},
			{A: "i", B: 9, C: 18, D: true, E: 0.9, F: 0.09, G: 9, H: 9, I: 9},
		}, slices.Collect(r))
	})
}

func TestZipBy(t *testing.T) {
	t.Parallel()

	t.Run("2 sequences", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := ZipBy2(
			values("a", "b"),
			values(1, 2),
			lo.T2[string, int],
		)

		assertSeqSupportBreak(t, r)

		is.Equal([]lo.Tuple2[string, int]{
			{A: "a", B: 1},
			{A: "b", B: 2},
		}, slices.Collect(r))
	})

	t.Run("3 sequences", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := ZipBy3(
			values("a", "b", "c"),
			values(1, 2, 3),
			values(4, 5, 6),
			lo.T3[string, int, int],
		)

		assertSeqSupportBreak(t, r)

		is.Equal([]lo.Tuple3[string, int, int]{
			{A: "a", B: 1, C: 4},
			{A: "b", B: 2, C: 5},
			{A: "c", B: 3, C: 6},
		}, slices.Collect(r))
	})

	t.Run("4 sequences", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := ZipBy4(
			values("a", "b", "c", "d"),
			values(1, 2, 3, 4),
			values(5, 6, 7, 8),
			values(true, true, true, true),
			lo.T4[string, int, int, bool],
		)

		assertSeqSupportBreak(t, r)

		is.Equal([]lo.Tuple4[string, int, int, bool]{
			{A: "a", B: 1, C: 5, D: true},
			{A: "b", B: 2, C: 6, D: true},
			{A: "c", B: 3, C: 7, D: true},
			{A: "d", B: 4, C: 8, D: true},
		}, slices.Collect(r))
	})

	t.Run("5 sequences", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := ZipBy5(
			values("a", "b", "c", "d", "e"),
			values(1, 2, 3, 4, 5),
			values(6, 7, 8, 9, 10),
			values(true, true, true, true, true),
			values[float32](0.1, 0.2, 0.3, 0.4, 0.5),
			lo.T5[string, int, int, bool, float32],
		)

		assertSeqSupportBreak(t, r)

		is.Equal([]lo.Tuple5[string, int, int, bool, float32]{
			{A: "a", B: 1, C: 6, D: true, E: 0.1},
			{A: "b", B: 2, C: 7, D: true, E: 0.2},
			{A: "c", B: 3, C: 8, D: true, E: 0.3},
			{A: "d", B: 4, C: 9, D: true, E: 0.4},
			{A: "e", B: 5, C: 10, D: true, E: 0.5},
		}, slices.Collect(r))
	})

	t.Run("6 sequences", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := ZipBy6(
			values("a", "b", "c", "d", "e", "f"),
			values(1, 2, 3, 4, 5, 6),
			values(7, 8, 9, 10, 11, 12),
			values(true, true, true, true, true, true),
			values[float32](0.1, 0.2, 0.3, 0.4, 0.5, 0.6),
			values(0.01, 0.02, 0.03, 0.04, 0.05, 0.06),
			lo.T6[string, int, int, bool, float32, float64],
		)

		assertSeqSupportBreak(t, r)

		is.Equal([]lo.Tuple6[string, int, int, bool, float32, float64]{
			{A: "a", B: 1, C: 7, D: true, E: 0.1, F: 0.01},
			{A: "b", B: 2, C: 8, D: true, E: 0.2, F: 0.02},
			{A: "c", B: 3, C: 9, D: true, E: 0.3, F: 0.03},
			{A: "d", B: 4, C: 10, D: true, E: 0.4, F: 0.04},
			{A: "e", B: 5, C: 11, D: true, E: 0.5, F: 0.05},
			{A: "f", B: 6, C: 12, D: true, E: 0.6, F: 0.06},
		}, slices.Collect(r))
	})

	t.Run("7 sequences", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := ZipBy7(
			values("a", "b", "c", "d", "e", "f", "g"),
			values(1, 2, 3, 4, 5, 6, 7),
			values(8, 9, 10, 11, 12, 13, 14),
			values(true, true, true, true, true, true, true),
			values[float32](0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7),
			values(0.01, 0.02, 0.03, 0.04, 0.05, 0.06, 0.07),
			values[int8](1, 2, 3, 4, 5, 6, 7),
			lo.T7[string, int, int, bool, float32, float64, int8],
		)

		assertSeqSupportBreak(t, r)

		is.Equal([]lo.Tuple7[string, int, int, bool, float32, float64, int8]{
			{A: "a", B: 1, C: 8, D: true, E: 0.1, F: 0.01, G: 1},
			{A: "b", B: 2, C: 9, D: true, E: 0.2, F: 0.02, G: 2},
			{A: "c", B: 3, C: 10, D: true, E: 0.3, F: 0.03, G: 3},
			{A: "d", B: 4, C: 11, D: true, E: 0.4, F: 0.04, G: 4},
			{A: "e", B: 5, C: 12, D: true, E: 0.5, F: 0.05, G: 5},
			{A: "f", B: 6, C: 13, D: true, E: 0.6, F: 0.06, G: 6},
			{A: "g", B: 7, C: 14, D: true, E: 0.7, F: 0.07, G: 7},
		}, slices.Collect(r))
	})

	t.Run("8 sequences", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := ZipBy8(
			values("a", "b", "c", "d", "e", "f", "g", "h"),
			values(1, 2, 3, 4, 5, 6, 7, 8),
			values(9, 10, 11, 12, 13, 14, 15, 16),
			values(true, true, true, true, true, true, true, true),
			values[float32](0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8),
			values(0.01, 0.02, 0.03, 0.04, 0.05, 0.06, 0.07, 0.08),
			values[int8](1, 2, 3, 4, 5, 6, 7, 8),
			values[int16](1, 2, 3, 4, 5, 6, 7, 8),
			lo.T8[string, int, int, bool, float32, float64, int8, int16],
		)

		assertSeqSupportBreak(t, r)

		is.Equal([]lo.Tuple8[string, int, int, bool, float32, float64, int8, int16]{
			{A: "a", B: 1, C: 9, D: true, E: 0.1, F: 0.01, G: 1, H: 1},
			{A: "b", B: 2, C: 10, D: true, E: 0.2, F: 0.02, G: 2, H: 2},
			{A: "c", B: 3, C: 11, D: true, E: 0.3, F: 0.03, G: 3, H: 3},
			{A: "d", B: 4, C: 12, D: true, E: 0.4, F: 0.04, G: 4, H: 4},
			{A: "e", B: 5, C: 13, D: true, E: 0.5, F: 0.05, G: 5, H: 5},
			{A: "f", B: 6, C: 14, D: true, E: 0.6, F: 0.06, G: 6, H: 6},
			{A: "g", B: 7, C: 15, D: true, E: 0.7, F: 0.07, G: 7, H: 7},
			{A: "h", B: 8, C: 16, D: true, E: 0.8, F: 0.08, G: 8, H: 8},
		}, slices.Collect(r))
	})

	t.Run("9 sequences", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := ZipBy9(
			values("a", "b", "c", "d", "e", "f", "g", "h", "i"),
			values(1, 2, 3, 4, 5, 6, 7, 8, 9),
			values(10, 11, 12, 13, 14, 15, 16, 17, 18),
			values(true, true, true, true, true, true, true, true, true),
			values[float32](0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9),
			values(0.01, 0.02, 0.03, 0.04, 0.05, 0.06, 0.07, 0.08, 0.09),
			values[int8](1, 2, 3, 4, 5, 6, 7, 8, 9),
			values[int16](1, 2, 3, 4, 5, 6, 7, 8, 9),
			values[int32](1, 2, 3, 4, 5, 6, 7, 8, 9),
			lo.T9[string, int, int, bool, float32, float64, int8, int16, int32],
		)

		assertSeqSupportBreak(t, r)

		is.Equal([]lo.Tuple9[string, int, int, bool, float32, float64, int8, int16, int32]{
			{A: "a", B: 1, C: 10, D: true, E: 0.1, F: 0.01, G: 1, H: 1, I: 1},
			{A: "b", B: 2, C: 11, D: true, E: 0.2, F: 0.02, G: 2, H: 2, I: 2},
			{A: "c", B: 3, C: 12, D: true, E: 0.3, F: 0.03, G: 3, H: 3, I: 3},
			{A: "d", B: 4, C: 13, D: true, E: 0.4, F: 0.04, G: 4, H: 4, I: 4},
			{A: "e", B: 5, C: 14, D: true, E: 0.5, F: 0.05, G: 5, H: 5, I: 5},
			{A: "f", B: 6, C: 15, D: true, E: 0.6, F: 0.06, G: 6, H: 6, I: 6},
			{A: "g", B: 7, C: 16, D: true, E: 0.7, F: 0.07, G: 7, H: 7, I: 7},
			{A: "h", B: 8, C: 17, D: true, E: 0.8, F: 0.08, G: 8, H: 8, I: 8},
			{A: "i", B: 9, C: 18, D: true, E: 0.9, F: 0.09, G: 9, H: 9, I: 9},
		}, slices.Collect(r))
	})
}

func TestCrossJoin(t *testing.T) {
	t.Parallel()

	listOne := values("a", "b", "c")
	listTwo := values(1, 2, 3)
	emptyList := values[any]()
	mixedList := values[any](9.6, 4, "foobar")

	t.Run("empty first list", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		results := CrossJoin2(emptyList, listTwo)
		is.Empty(slices.Collect(results))
	})

	t.Run("empty second list", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		results := CrossJoin2(listOne, emptyList)
		is.Empty(slices.Collect(results))
	})

	t.Run("both lists empty", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		results := CrossJoin2(emptyList, emptyList)
		is.Empty(slices.Collect(results))
	})

	t.Run("single element first list", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		results := CrossJoin2(values("a"), listTwo)
		is.Equal([]lo.Tuple2[string, int]{lo.T2("a", 1), lo.T2("a", 2), lo.T2("a", 3)}, slices.Collect(results))
	})

	t.Run("single element second list", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		results := CrossJoin2(listOne, values(1))
		is.Equal([]lo.Tuple2[string, int]{lo.T2("a", 1), lo.T2("b", 1), lo.T2("c", 1)}, slices.Collect(results))
	})

	t.Run("multiple elements both lists", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		results := CrossJoin2(listOne, listTwo)
		is.Equal([]lo.Tuple2[string, int]{lo.T2("a", 1), lo.T2("a", 2), lo.T2("a", 3), lo.T2("b", 1), lo.T2("b", 2), lo.T2("b", 3), lo.T2("c", 1), lo.T2("c", 2), lo.T2("c", 3)}, slices.Collect(results))
	})

	t.Run("mixed type second list", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		results := CrossJoin2(listOne, mixedList)
		is.Equal([]lo.Tuple2[string, any]{lo.T2[string, any]("a", 9.6), lo.T2[string, any]("a", 4), lo.T2[string, any]("a", "foobar"), lo.T2[string, any]("b", 9.6), lo.T2[string, any]("b", 4), lo.T2[string, any]("b", "foobar"), lo.T2[string, any]("c", 9.6), lo.T2[string, any]("c", 4), lo.T2[string, any]("c", "foobar")}, slices.Collect(results))
	})
}

func TestCrossJoinBy(t *testing.T) {
	t.Parallel()

	listOne := values("a", "b", "c")
	listTwo := values(1, 2, 3)
	emptyList := values[any]()
	mixedList := values[any](9.6, 4, "foobar")

	t.Run("empty first list", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		results := CrossJoinBy2(emptyList, listTwo, lo.T2[any, int])
		is.Empty(slices.Collect(results))
	})

	t.Run("empty second list", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		results := CrossJoinBy2(listOne, emptyList, lo.T2[string, any])
		is.Empty(slices.Collect(results))
	})

	t.Run("both lists empty", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		results := CrossJoinBy2(emptyList, emptyList, lo.T2[any, any])
		is.Empty(slices.Collect(results))
	})

	t.Run("single element first list", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		results := CrossJoinBy2(values("a"), listTwo, lo.T2[string, int])
		is.Equal([]lo.Tuple2[string, int]{lo.T2("a", 1), lo.T2("a", 2), lo.T2("a", 3)}, slices.Collect(results))
	})

	t.Run("single element second list", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		results := CrossJoinBy2(listOne, values(1), lo.T2[string, int])
		is.Equal([]lo.Tuple2[string, int]{lo.T2("a", 1), lo.T2("b", 1), lo.T2("c", 1)}, slices.Collect(results))
	})

	t.Run("multiple elements both lists", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		results := CrossJoinBy2(listOne, listTwo, lo.T2[string, int])
		assertSeqSupportBreak(t, results)
		is.Equal([]lo.Tuple2[string, int]{lo.T2("a", 1), lo.T2("a", 2), lo.T2("a", 3), lo.T2("b", 1), lo.T2("b", 2), lo.T2("b", 3), lo.T2("c", 1), lo.T2("c", 2), lo.T2("c", 3)}, slices.Collect(results))
	})

	t.Run("mixed type second list", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		results := CrossJoinBy2(listOne, mixedList, lo.T2[string, any])
		is.Equal([]lo.Tuple2[string, any]{lo.T2[string, any]("a", 9.6), lo.T2[string, any]("a", 4), lo.T2[string, any]("a", "foobar"), lo.T2[string, any]("b", 9.6), lo.T2[string, any]("b", 4), lo.T2[string, any]("b", "foobar"), lo.T2[string, any]("c", 9.6), lo.T2[string, any]("c", 4), lo.T2[string, any]("c", "foobar")}, slices.Collect(results))
	})

	t.Run("3 lists", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := CrossJoinBy3(values("a"), values(1), values(10, 20), lo.T3[string, int, int])
		assertSeqSupportBreak(t, r)
		is.Equal([]lo.Tuple3[string, int, int]{
			lo.T3("a", 1, 10),
			lo.T3("a", 1, 20),
		}, slices.Collect(r))
	})

	t.Run("4 lists", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := CrossJoinBy4(values("a"), values(1), values(true), values(10, 20), lo.T4[string, int, bool, int])
		assertSeqSupportBreak(t, r)
		is.Equal([]lo.Tuple4[string, int, bool, int]{
			lo.T4("a", 1, true, 10),
			lo.T4("a", 1, true, 20),
		}, slices.Collect(r))
	})

	t.Run("5 lists", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := CrossJoinBy5(values("a"), values(1), values(true), values[float32](0.5), values(10, 20), lo.T5[string, int, bool, float32, int])
		assertSeqSupportBreak(t, r)
		is.Equal([]lo.Tuple5[string, int, bool, float32, int]{
			lo.T5[string, int, bool, float32, int]("a", 1, true, 0.5, 10),
			lo.T5[string, int, bool, float32, int]("a", 1, true, 0.5, 20),
		}, slices.Collect(r))
	})

	t.Run("6 lists", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := CrossJoinBy6(values("a"), values(1), values(true), values[float32](0.5), values(0.05), values(10, 20), lo.T6[string, int, bool, float32, float64, int])
		assertSeqSupportBreak(t, r)
		is.Equal([]lo.Tuple6[string, int, bool, float32, float64, int]{
			lo.T6[string, int, bool, float32, float64, int]("a", 1, true, 0.5, 0.05, 10),
			lo.T6[string, int, bool, float32, float64, int]("a", 1, true, 0.5, 0.05, 20),
		}, slices.Collect(r))
	})

	t.Run("7 lists", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := CrossJoinBy7(values("a"), values(1), values(true), values[float32](0.5), values(0.05), values[int8](7), values(10, 20), lo.T7[string, int, bool, float32, float64, int8, int])
		assertSeqSupportBreak(t, r)
		is.Equal([]lo.Tuple7[string, int, bool, float32, float64, int8, int]{
			lo.T7[string, int, bool, float32, float64, int8, int]("a", 1, true, 0.5, 0.05, 7, 10),
			lo.T7[string, int, bool, float32, float64, int8, int]("a", 1, true, 0.5, 0.05, 7, 20),
		}, slices.Collect(r))
	})

	t.Run("8 lists", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := CrossJoinBy8(values("a"), values(1), values(true), values[float32](0.5), values(0.05), values[int8](7), values[int16](8), values(10, 20), lo.T8[string, int, bool, float32, float64, int8, int16, int])
		assertSeqSupportBreak(t, r)
		is.Equal([]lo.Tuple8[string, int, bool, float32, float64, int8, int16, int]{
			lo.T8[string, int, bool, float32, float64, int8, int16, int]("a", 1, true, 0.5, 0.05, 7, 8, 10),
			lo.T8[string, int, bool, float32, float64, int8, int16, int]("a", 1, true, 0.5, 0.05, 7, 8, 20),
		}, slices.Collect(r))
	})

	t.Run("9 lists", func(t *testing.T) {
		t.Parallel()
		is := assert.New(t)

		r := CrossJoinBy9(values("a"), values(1), values(true), values[float32](0.5), values(0.05), values[int8](7), values[int16](8), values[int32](9), values(10, 20), lo.T9[string, int, bool, float32, float64, int8, int16, int32, int])
		assertSeqSupportBreak(t, r)
		is.Equal([]lo.Tuple9[string, int, bool, float32, float64, int8, int16, int32, int]{
			lo.T9[string, int, bool, float32, float64, int8, int16, int32, int]("a", 1, true, 0.5, 0.05, 7, 8, 9, 10),
			lo.T9[string, int, bool, float32, float64, int8, int16, int32, int]("a", 1, true, 0.5, 0.05, 7, 8, 9, 20),
		}, slices.Collect(r))
	})
}

func TestCrossJoinBy_singleUseSequences(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	// once returns a sequence that can be read a single time, like a channel or a reader.
	once := func(v ...int) iter.Seq[int] {
		return func(yield func(int) bool) {
			for len(v) > 0 {
				item := v[0]
				v = v[1:]
				if !yield(item) {
					return
				}
			}
		}
	}

	is.Equal([]lo.Tuple2[string, int]{lo.T2("a", 1), lo.T2("a", 2), lo.T2("b", 1), lo.T2("b", 2), lo.T2("c", 1), lo.T2("c", 2)}, slices.Collect(CrossJoin2(values("a", "b", "c"), once(1, 2))))
	is.Equal([]lo.Tuple3[string, int, int]{
		lo.T3("a", 1, 10), lo.T3("a", 1, 20), lo.T3("a", 2, 10), lo.T3("a", 2, 20),
		lo.T3("b", 1, 10), lo.T3("b", 1, 20), lo.T3("b", 2, 10), lo.T3("b", 2, 20),
	}, slices.Collect(CrossJoinBy3(values("a", "b"), once(1, 2), once(10, 20), lo.T3[string, int, int])))

	// inner lists are still read lazily, so an endless inner list works with an early break
	endless := func(yield func(int) bool) {
		for i := 0; ; i++ {
			if !yield(i) {
				return
			}
		}
	}
	var got []lo.Tuple2[string, int]
	for item := range CrossJoin2(values("a"), endless) {
		got = append(got, item)
		if len(got) == 3 {
			break
		}
	}
	is.Equal([]lo.Tuple2[string, int]{lo.T2("a", 0), lo.T2("a", 1), lo.T2("a", 2)}, got)
}
