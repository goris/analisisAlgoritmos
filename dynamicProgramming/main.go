package main

import "fmt"

const (
	backpackCapacity = 140
	ropeLength       = 11
)

func main() {
	fmt.Println("=== Problema 1: Mochila ===")
	fmt.Println()
	solveBackpack()

	fmt.Println()
	fmt.Println("=== Problema 2: Corte de cuerda ===")
	fmt.Println()
	solveRope()

	fmt.Println()
	fmt.Println("=== Problema 3: Multiplicación de matrices en cadena ===")
	fmt.Println()
	solveMatrixChain()
}

func solveBackpack() {
	items := assignmentItems

	fmt.Printf("Capacidad de la mochila: %d\n\n", backpackCapacity)
	fmt.Println("Objeto  Valor  Peso")
	for i, it := range items {
		fmt.Printf("%6d  %5d  %4d\n", i+1, it.value, it.weight)
	}
	fmt.Println()

	table := buildTable(items, backpackCapacity)
	if len(table) != len(items)+1 || len(table[len(items)]) != backpackCapacity+1 {
		fmt.Println("La tabla no tiene el tamaño esperado; falta implementar buildTable.")
		return
	}

	chosen := chosenItems(items, backpackCapacity, table)
	totalWeight := 0
	for _, n := range chosen {
		totalWeight += items[n-1].weight
	}

	fmt.Printf("Valor óptimo: %d\n", table[len(items)][backpackCapacity])
	fmt.Printf("Objetos elegidos: %v\n", chosen)
	fmt.Printf("Peso total: %d\n", totalWeight)
}

func solveRope() {
	prices := ropePrices

	fmt.Printf("Largo de la cuerda: %d\n\n", ropeLength)

	revenue, firstPiece := cutRope(prices, ropeLength)
	if len(revenue) != ropeLength+1 || len(firstPiece) != ropeLength+1 {
		fmt.Println("Las tablas no tienen el tamaño esperado; falta implementar cutRope.")
		return
	}

	fmt.Println("Largo  Precio  Mejor valor  Primer corte")
	for n := 1; n <= ropeLength; n++ {
		fmt.Printf("%5d  %6d  %11d  %12d\n", n, prices[n], revenue[n], firstPiece[n])
	}
	fmt.Println()

	pieces := ropePieces(firstPiece, ropeLength)

	fmt.Printf("Valor óptimo: %d\n", revenue[ropeLength])
	fmt.Printf("Piezas: %v\n", pieces)
}

func solveMatrixChain() {
	p := chainDims
	n := len(p) - 1

	fmt.Printf("p = %v\n\n", p)
	fmt.Println("Matriz  Dimensiones")
	for i := 1; i <= n; i++ {
		fmt.Printf("%6s  %d x %d\n", fmt.Sprintf("A%d", i), p[i-1], p[i])
	}
	fmt.Println()

	m, s := matrixChainOrder(p)
	if len(m) != n+1 || len(s) != n+1 || len(m[1]) != n+1 || len(s[1]) != n+1 {
		fmt.Println("Las tablas no tienen el tamaño esperado; falta implementar matrixChainOrder.")
		return
	}

	fmt.Println("m[i][j] (mínimo de multiplicaciones escalares):")
	printTriangle(m, n, 0)
	fmt.Println("s[i][j] (k donde se divide la cadena):")
	printTriangle(s, n, 1)

	fmt.Printf("Mínimo de multiplicaciones escalares: %d\n", m[1][n])
	fmt.Printf("Parentización óptima: %s\n", parenthesize(s, 1, n))
}

func printTriangle(table [][]int, n, offset int) {
	fmt.Print("i\\j")
	for j := 1 + offset; j <= n; j++ {
		fmt.Printf("%7d", j)
	}
	fmt.Println()
	for i := 1; i <= n-offset; i++ {
		fmt.Printf("%3d", i)
		for j := 1 + offset; j <= n; j++ {
			if j < i+offset {
				fmt.Printf("%7s", "")
			} else {
				fmt.Printf("%7d", table[i][j])
			}
		}
		fmt.Println()
	}
	fmt.Println()
}
