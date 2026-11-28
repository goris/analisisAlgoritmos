package main

import (
	"fmt"
	"slices"
	"testing"
)

type chainCase struct {
	name string
	p    []int
	// order is the only best order of A1..An. It is "" when there is a tie,
	// so any best order is accepted.
	order string
}

var chainCases = []chainCase{
	{name: "assignment", p: chainDims, order: "((A1A2)((A3A4)(A5A6)))"},
	{name: "CLRS figure 15.5", p: []int{30, 35, 15, 5, 10, 20, 25}, order: "((A1(A2A3))((A4A5)A6))"},
	{name: "left first is best", p: []int{10, 100, 5, 50}, order: "((A1A2)A3)"},
	{name: "right first is best", p: []int{50, 5, 100, 10}, order: "(A1(A2A3))"},
	{name: "tie", p: []int{1, 1, 1, 1}, order: ""},
	{name: "two matrices", p: []int{10, 20, 30}, order: "(A1A2)"},
	{name: "one matrix", p: []int{10, 20}, order: "A1"},
}

// Step 1.
func TestMatrixChainOrder(t *testing.T) {
	for _, tt := range chainCases {
		t.Run(tt.name, func(t *testing.T) {
			n := len(tt.p) - 1
			m, s := matrixChainOrder(tt.p)
			checkSquare(t, "m", m, n+1)
			checkSquare(t, "s", s, n+1)
			best := bestCosts(tt.p)

			for i := 1; i <= n; i++ {
				for j := i; j <= n; j++ {
					if m[i][j] != best[i][j] {
						t.Fatalf("m[%d][%d] = %d; expected: %d (fewest multiplications for A%d..A%d)", i, j, m[i][j], best[i][j], i, j)
					}
				}
			}

			for i := 1; i <= n; i++ {
				for j := i + 1; j <= n; j++ {
					k := s[i][j]
					if k < i || k >= j {
						t.Fatalf("s[%d][%d] = %d; expected a split between %d and %d", i, j, k, i, j-1)
					}
					cost := best[i][k] + best[k+1][j] + tt.p[i-1]*tt.p[k]*tt.p[j]
					if cost != best[i][j] {
						t.Fatalf(
							"s[%d][%d] = %d is not a best split: (A%d..A%d)(A%d..A%d) costs %d; expected: %d",
							i, j, k, i, k, k+1, j, cost, best[i][j],
						)
					}
				}
			}
		})
	}
}

func TestMatrixChainOrderAssignmentCost(t *testing.T) {
	m, _ := matrixChainOrder(chainDims)
	n := len(chainDims) - 1
	checkSquare(t, "m", m, n+1)

	if m[1][n] != 2010 {
		t.Errorf("m[1][%d] = %d; expected: 2010", n, m[1][n])
	}
}

// Step 2. s here comes from a brute-force search, not from matrixChainOrder,
// so this step can be tested on its own.
func TestParenthesize(t *testing.T) {
	for _, tt := range chainCases {
		t.Run(tt.name, func(t *testing.T) {
			n := len(tt.p) - 1
			s := referenceSplits(tt.p)
			original := cloneTable(s)

			order := parenthesize(s, 1, n)
			checkOrder(t, tt.p, 1, n, order, bestCosts(tt.p)[1][n])

			if tt.order != "" && order != tt.order {
				t.Errorf("parenthesize(s, 1, %d) = %q; expected: %q", n, order, tt.order)
			}
			if !tablesEqual(s, original) {
				t.Errorf("parenthesize modified s")
			}
		})
	}
}

func TestParenthesizeSubchain(t *testing.T) {
	s := referenceSplits(chainDims)

	order := parenthesize(s, 3, 6)
	checkOrder(t, chainDims, 3, 6, order, bestCosts(chainDims)[3][6])

	if order != "((A3A4)(A5A6))" {
		t.Errorf("parenthesize(s, 3, 6) = %q; expected: %q", order, "((A3A4)(A5A6))")
	}
}

func checkSquare(t *testing.T, name string, table [][]int, size int) {
	t.Helper()

	if len(table) != size {
		t.Fatalf("%s has %d rows; expected: %d (indexes 0..%d, row 0 unused)", name, len(table), size, size-1)
	}
	for i, row := range table {
		if len(row) != size {
			t.Fatalf("%s[%d] has %d columns; expected: %d", name, i, len(row), size)
		}
	}
}

// checkOrder reads the text back with its own parser, so it checks that the
// order is well formed and costs what it should, not just that it looks right.
func checkOrder(t *testing.T, p []int, i, j int, order string, best int) {
	t.Helper()

	parsed, err := parseOrder(p, order)
	if err != nil {
		t.Fatalf("parenthesize(s, %d, %d) = %q is not a valid order: %v", i, j, order, err)
	}
	if parsed.first != i || parsed.last != j {
		t.Fatalf("parenthesize(s, %d, %d) = %q multiplies A%d..A%d; expected A%d..A%d", i, j, order, parsed.first, parsed.last, i, j)
	}
	if parsed.cost != best {
		t.Errorf("parenthesize(s, %d, %d) = %q costs %d; expected the best cost %d", i, j, order, parsed.cost, best)
	}
}

type chainOrder struct {
	cost  int
	split int
	text  string
}

// allOrders lists every way to multiply Ai..Aj, with no memoization, so it
// does not share any logic with the dynamic programming solution.
func allOrders(p []int, i, j int) []chainOrder {
	if i == j {
		return []chainOrder{{text: fmt.Sprintf("A%d", i)}}
	}

	var orders []chainOrder
	for k := i; k < j; k++ {
		for _, left := range allOrders(p, i, k) {
			for _, right := range allOrders(p, k+1, j) {
				orders = append(orders, chainOrder{
					cost:  left.cost + right.cost + p[i-1]*p[k]*p[j],
					split: k,
					text:  "(" + left.text + right.text + ")",
				})
			}
		}
	}
	return orders
}

func bestOrder(p []int, i, j int) chainOrder {
	orders := allOrders(p, i, j)
	return slices.MinFunc(orders, func(a, b chainOrder) int { return a.cost - b.cost })
}

func bestCosts(p []int) [][]int {
	n := len(p) - 1
	best := make([][]int, n+1)
	for i := range best {
		best[i] = make([]int, n+1)
	}
	for i := 1; i <= n; i++ {
		for j := i; j <= n; j++ {
			best[i][j] = bestOrder(p, i, j).cost
		}
	}
	return best
}

func referenceSplits(p []int) [][]int {
	n := len(p) - 1
	s := make([][]int, n+1)
	for i := range s {
		s[i] = make([]int, n+1)
	}
	for i := 1; i <= n; i++ {
		for j := i + 1; j <= n; j++ {
			s[i][j] = bestOrder(p, i, j).split
		}
	}
	return s
}

type parsedOrder struct {
	first, last int
	rows, cols  int
	cost        int
}

func parseOrder(p []int, text string) (parsedOrder, error) {
	pos := 0
	result, err := parseNode(p, text, &pos)
	if err != nil {
		return parsedOrder{}, err
	}
	if pos != len(text) {
		return parsedOrder{}, fmt.Errorf("unexpected %q after position %d", text[pos:], pos)
	}
	return result, nil
}

// parseNode reads either a matrix "Ai" or "(" left right ")".
func parseNode(p []int, text string, pos *int) (parsedOrder, error) {
	if *pos >= len(text) {
		return parsedOrder{}, fmt.Errorf("text ends too early")
	}

	switch text[*pos] {
	case 'A':
		*pos++
		start := *pos
		index := 0
		for *pos < len(text) && text[*pos] >= '0' && text[*pos] <= '9' {
			index = index*10 + int(text[*pos]-'0')
			*pos++
		}
		if *pos == start {
			return parsedOrder{}, fmt.Errorf("A without a number at position %d", start)
		}
		if index < 1 || index >= len(p) {
			return parsedOrder{}, fmt.Errorf("there is no matrix A%d", index)
		}
		return parsedOrder{first: index, last: index, rows: p[index-1], cols: p[index]}, nil

	case '(':
		*pos++
		left, err := parseNode(p, text, pos)
		if err != nil {
			return parsedOrder{}, err
		}
		right, err := parseNode(p, text, pos)
		if err != nil {
			return parsedOrder{}, err
		}
		if *pos >= len(text) || text[*pos] != ')' {
			return parsedOrder{}, fmt.Errorf("expected ')' at position %d; each pair of parentheses holds exactly two parts", *pos)
		}
		*pos++
		if left.last+1 != right.first {
			return parsedOrder{}, fmt.Errorf("A%d..A%d is followed by A%d..A%d; matrices must stay in order", left.first, left.last, right.first, right.last)
		}
		return parsedOrder{
			first: left.first,
			last:  right.last,
			rows:  left.rows,
			cols:  right.cols,
			cost:  left.cost + right.cost + left.rows*left.cols*right.cols,
		}, nil

	default:
		return parsedOrder{}, fmt.Errorf("unexpected %q at position %d", text[*pos], *pos)
	}
}
