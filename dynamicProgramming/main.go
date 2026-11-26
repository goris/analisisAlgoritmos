package main

import "fmt"

func main() {
	items := assignmentItems
	capacity := assignmentCapacity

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
