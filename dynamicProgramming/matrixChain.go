package main

import "fmt"

func matrixChainOrder(p []int) (m [][]int, s [][]int) {
	n := len(p) - 1
	table := make([][]int, n+1)
	for i := range table {
		table[i] = make([]int, n+1)
	}

	split := make([][]int, n+1)
	for i := range split {
		split[i] = make([]int, n+1)
	}

	for l := 2; l <= n; l++ {
		for i := 1; i <= n-l+1; i++ {
			j := i + l - 1
			table[i][j] = 1<<31 - 1 // Antes de hacer la multiplicación, asumimos que es un numero muy grande.
			for k := i; k < j; k++ {
				q := table[i][k] + table[k+1][j] + p[i-1]*p[k]*p[j]
				if q < table[i][j] {
					table[i][j] = q
					split[i][j] = k
				}
			}
		}
	}

	return table, split
}

func parenthesize(s [][]int, i, j int) string {
	if i == j {
		return fmt.Sprintf("A%d", i)
	}
	k := s[i][j]
	return fmt.Sprintf("(%s%s)", parenthesize(s, i, k), parenthesize(s, k+1, j))
}
