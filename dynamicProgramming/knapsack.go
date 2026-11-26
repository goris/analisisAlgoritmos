package main

type item struct {
	value  int
	weight int
}

func buildTable(items []item, capacity int) [][]int {
	// TODO: return a table with len(items)+1 rows and capacity+1 columns.
	// table[i][c] is the best value you can carry using only the first i items
	// with capacity c. Row 0 (no items) and column 0 (no capacity) are all 0.
	// For each item, choose the better of leaving it out or taking it (if it fits).
	return nil
}

func chosenItems(items []item, capacity int, table [][]int) []int {
	// TODO: start at table[len(items)][capacity] and walk back up the rows.
	// If a cell differs from the one just above it, item i was taken: record it
	// and subtract its weight from the capacity. Return the item numbers
	// counting from 1, like the assignment table, in increasing order.
	return nil
}
