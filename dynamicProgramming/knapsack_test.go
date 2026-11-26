package main

import (
	"slices"
	"testing"
)

type knapsackCase struct {
	name     string
	items    []item
	capacity int
	// chosen is the only optimal set of items, counting from 1. It is nil when
	// there is a tie, so any optimal set is accepted.
	chosen []int
}

var knapsackCases = []knapsackCase{
	{
		name:     "assignment",
		items:    assignmentItems,
		capacity: assignmentCapacity,
		chosen:   []int{4, 5, 8, 10},
	},
	{
		// Taking the best value per unit of weight first gives 1+2 = 160.
		name:     "greedy by ratio fails",
		items:    []item{{value: 60, weight: 10}, {value: 100, weight: 20}, {value: 120, weight: 30}},
		capacity: 50,
		chosen:   []int{2, 3},
	},
	{
		name:     "everything fits",
		items:    []item{{value: 1, weight: 1}, {value: 2, weight: 2}, {value: 3, weight: 3}},
		capacity: 6,
		chosen:   []int{1, 2, 3},
	},
	{
		name:     "tie between two items",
		items:    []item{{value: 5, weight: 3}, {value: 5, weight: 3}},
		capacity: 3,
		chosen:   nil,
	},
	{
		name:     "only item too heavy",
		items:    []item{{value: 10, weight: 5}},
		capacity: 4,
		chosen:   []int{},
	},
	{
		name:     "no items",
		items:    []item{},
		capacity: 10,
		chosen:   []int{},
	},
	{
		name:     "zero capacity",
		items:    assignmentItems,
		capacity: 0,
		chosen:   []int{},
	},
}

// Step 1.
func TestBuildTable(t *testing.T) {
	for _, tt := range knapsackCases {
		t.Run(tt.name, func(t *testing.T) {
			table := buildTable(tt.items, tt.capacity)
			checkTableShape(t, table, len(tt.items), tt.capacity)

			for i := range table {
				for c := range table[i] {
					expected := bestValue(tt.items[:i], c)
					if table[i][c] != expected {
						t.Fatalf(
							"table[%d][%d] = %d; expected: %d (best value with the first %d items and capacity %d)",
							i, c, table[i][c], expected, i, c,
						)
					}
				}
			}
		})
	}
}

func TestBuildTableAssignmentValue(t *testing.T) {
	table := buildTable(assignmentItems, assignmentCapacity)
	checkTableShape(t, table, len(assignmentItems), assignmentCapacity)

	result := table[len(assignmentItems)][assignmentCapacity]
	if result != 143 {
		t.Errorf("optimal value = %d; expected: 143", result)
	}
}

// Step 2. The table here is built by brute force, not with buildTable, so this
// step can be tested on its own.
func TestChosenItems(t *testing.T) {
	for _, tt := range knapsackCases {
		t.Run(tt.name, func(t *testing.T) {
			table := referenceTable(tt.items, tt.capacity)
			original := cloneTable(table)
			best := table[len(tt.items)][tt.capacity]

			chosen := chosenItems(tt.items, tt.capacity, table)

			for i, n := range chosen {
				if n < 1 || n > len(tt.items) {
					t.Fatalf("chosen = %v; item %d does not exist (items go from 1 to %d)", chosen, n, len(tt.items))
				}
				if i > 0 && chosen[i-1] >= n {
					t.Fatalf("chosen = %v; expected item numbers in increasing order, each once", chosen)
				}
			}

			value, weight := 0, 0
			for _, n := range chosen {
				value += tt.items[n-1].value
				weight += tt.items[n-1].weight
			}
			if weight > tt.capacity {
				t.Errorf("chosen = %v weighs %d; capacity is %d", chosen, weight, tt.capacity)
			}
			if value != best {
				t.Errorf("chosen = %v is worth %d; expected the optimal value %d", chosen, value, best)
			}
			if tt.chosen != nil && !slices.Equal(chosen, tt.chosen) {
				t.Errorf("chosen = %v; expected: %v", chosen, tt.chosen)
			}
			if !tablesEqual(table, original) {
				t.Errorf("chosenItems modified the table")
			}
		})
	}
}

func checkTableShape(t *testing.T, table [][]int, n, capacity int) {
	t.Helper()

	if len(table) != n+1 {
		t.Fatalf("table has %d rows; expected: %d (one per item plus row 0)", len(table), n+1)
	}
	for i, row := range table {
		if len(row) != capacity+1 {
			t.Fatalf("table[%d] has %d columns; expected: %d (capacities 0..%d)", i, len(row), capacity+1, capacity)
		}
	}
}

// bestValue tries every subset of items, so it does not share any logic with
// the dynamic programming solution.
func bestValue(items []item, capacity int) int {
	best := 0
	for mask := range 1 << len(items) {
		value, weight := 0, 0
		for i, it := range items {
			if mask&(1<<i) != 0 {
				value += it.value
				weight += it.weight
			}
		}
		if weight <= capacity && value > best {
			best = value
		}
	}
	return best
}

func referenceTable(items []item, capacity int) [][]int {
	table := make([][]int, len(items)+1)
	for i := range table {
		table[i] = make([]int, capacity+1)
		for c := range table[i] {
			table[i][c] = bestValue(items[:i], c)
		}
	}
	return table
}

func cloneTable(table [][]int) [][]int {
	clone := make([][]int, len(table))
	for i, row := range table {
		clone[i] = slices.Clone(row)
	}
	return clone
}

func tablesEqual(a, b [][]int) bool {
	return slices.EqualFunc(a, b, func(x, y []int) bool { return slices.Equal(x, y) })
}
