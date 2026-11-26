package main

import "fmt"

const (
	capacity   = 140
	ropeLength = 11
)

func main() {
	fmt.Println("=== Problema 1: Mochila ===")
	fmt.Println()
	solveKnapsack()

	fmt.Println()
	fmt.Println("=== Problema 2: Corte de cuerda ===")
	fmt.Println()
	solveRope()
}

func solveKnapsack() {
	items := assignmentItems

	fmt.Printf("Capacidad de la mochila: %d\n\n", capacity)
	fmt.Println("Objeto  Valor  Peso")
	for i, it := range items {
		fmt.Printf("%6d  %5d  %4d\n", i+1, it.value, it.weight)
	}
	fmt.Println()

	table := buildTable(items, capacity)
	if len(table) != len(items)+1 || len(table[len(items)]) != capacity+1 {
		fmt.Println("La tabla no tiene el tamaño esperado; falta implementar buildTable.")
		return
	}

	chosen := chosenItems(items, capacity, table)
	totalWeight := 0
	for _, n := range chosen {
		totalWeight += items[n-1].weight
	}

	fmt.Printf("Valor óptimo: %d\n", table[len(items)][capacity])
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
