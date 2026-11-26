package main

import (
	"slices"
	"testing"
)

// Prices from the CLRS rod-cutting example (chapter 15).
var clrsPrices = []int{0, 1, 5, 8, 9, 10, 17, 17, 20, 24, 30}

type ropeCase struct {
	name   string
	prices []int
	length int
	// pieces is the only best cut, in any order. It is nil when there is a
	// tie, so any best cut is accepted.
	pieces []int
}

var ropeCases = []ropeCase{
	{name: "assignment, length 11", prices: ropePrices, length: 11, pieces: []int{11}},
	{name: "assignment, length 9", prices: ropePrices, length: 9, pieces: []int{8, 1}},
	{name: "assignment, length 7", prices: ropePrices, length: 7, pieces: []int{4, 3}},
	{name: "assignment, length 6 (tie: 6 or 3+3)", prices: ropePrices, length: 6, pieces: nil},
	{name: "assignment, length 1", prices: ropePrices, length: 1, pieces: []int{1}},
	{name: "assignment, length 0", prices: ropePrices, length: 0, pieces: []int{}},
	{name: "CLRS, length 4", prices: clrsPrices, length: 4, pieces: []int{2, 2}},
	{name: "CLRS, length 10", prices: clrsPrices, length: 10, pieces: []int{10}},
	{name: "short pieces are worth more", prices: []int{0, 3, 4, 5}, length: 3, pieces: []int{1, 1, 1}},
}

// Step 1.
func TestCutRope(t *testing.T) {
	for _, tt := range ropeCases {
		t.Run(tt.name, func(t *testing.T) {
			revenue, firstPiece := cutRope(tt.prices, tt.length)

			if len(revenue) != tt.length+1 {
				t.Fatalf("len(revenue) = %d; expected: %d (lengths 0..%d)", len(revenue), tt.length+1, tt.length)
			}
			if len(firstPiece) != tt.length+1 {
				t.Fatalf("len(firstPiece) = %d; expected: %d (lengths 0..%d)", len(firstPiece), tt.length+1, tt.length)
			}

			for n := 0; n <= tt.length; n++ {
				expected, _ := bestCut(tt.prices, n)
				if revenue[n] != expected {
					t.Fatalf("revenue[%d] = %d; expected: %d", n, revenue[n], expected)
				}
			}

			for n := 1; n <= tt.length; n++ {
				s := firstPiece[n]
				if s < 1 || s > n {
					t.Fatalf("firstPiece[%d] = %d; expected a piece of length 1..%d", n, s, n)
				}
				if tt.prices[s]+revenue[n-s] != revenue[n] {
					t.Fatalf(
						"firstPiece[%d] = %d is not part of a best cut: price %d + revenue[%d] %d = %d; expected: %d",
						n, s, tt.prices[s], n-s, revenue[n-s], tt.prices[s]+revenue[n-s], revenue[n],
					)
				}
			}
		})
	}
}

// Step 2. firstPiece here comes from a brute-force search, not from cutRope,
// so this step can be tested on its own.
func TestRopePieces(t *testing.T) {
	for _, tt := range ropeCases {
		t.Run(tt.name, func(t *testing.T) {
			firstPiece := referenceFirstPiece(tt.prices, tt.length)
			original := slices.Clone(firstPiece)
			best, _ := bestCut(tt.prices, tt.length)

			pieces := ropePieces(firstPiece, tt.length)

			total, value := 0, 0
			for _, p := range pieces {
				if p < 1 || p > tt.length {
					t.Fatalf("pieces = %v; piece %d is not a length from 1 to %d", pieces, p, tt.length)
				}
				total += p
				value += tt.prices[p]
			}
			if total != tt.length {
				t.Errorf("pieces = %v add up to %d; expected the rope length %d", pieces, total, tt.length)
			}
			if value != best {
				t.Errorf("pieces = %v are worth %d; expected the best value %d", pieces, value, best)
			}
			if tt.pieces != nil && !sameMultiset(pieces, tt.pieces) {
				t.Errorf("pieces = %v; expected: %v (any order)", pieces, tt.pieces)
			}
			if !slices.Equal(firstPiece, original) {
				t.Errorf("ropePieces modified firstPiece")
			}
		})
	}
}

// bestCut tries all 2^(n-1) ways to cut a rope of length n (cut or not at
// each of the n-1 marks), so it does not share any logic with the dynamic
// programming solution. It returns the best value and one cut that gets it.
func bestCut(prices []int, n int) (int, []int) {
	if n == 0 {
		return 0, []int{}
	}

	best, bestPieces := -1, []int(nil)
	for mask := range 1 << (n - 1) {
		var pieces []int
		start := 0
		for mark := 1; mark < n; mark++ {
			if mask&(1<<(mark-1)) != 0 {
				pieces = append(pieces, mark-start)
				start = mark
			}
		}
		pieces = append(pieces, n-start)

		value := 0
		for _, p := range pieces {
			value += prices[p]
		}
		if value > best {
			best, bestPieces = value, pieces
		}
	}
	return best, bestPieces
}

func referenceFirstPiece(prices []int, length int) []int {
	firstPiece := make([]int, length+1)
	for n := 1; n <= length; n++ {
		_, pieces := bestCut(prices, n)
		firstPiece[n] = pieces[0]
	}
	return firstPiece
}

func sameMultiset(a, b []int) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}
