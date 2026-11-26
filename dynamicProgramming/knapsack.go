package main

type item struct {
	value  int
	weight int
}

func buildTable(items []item, capacity int) [][]int {
	// Cada celda debe contener el valor óptimo que se puede obtener con los primeros i objetos y una capacidad c.
	// siendo table[i][c]
	table := make([][]int, len(items)+1)
	for i := range table {
		table[i] = make([]int, capacity+1)
	}

	for i := 1; i <= len(items); i++ {
		for c := 0; c <= capacity; c++ {
			// Si el item actual es demasiado pesado no podemos agregarlo.
			if items[i-1].weight > c {
				table[i][c] = table[i-1][c]
			} else {
				// Hay que decidir si es mejor que lo que ya tenemos
				valueWithout := table[i-1][c]
				valueWith := table[i-1][c-items[i-1].weight] + items[i-1].value
				if valueWith > valueWithout {
					table[i][c] = valueWith
				} else {
					table[i][c] = valueWithout
				}
			}
		}
	}
	return table
}

func chosenItems(items []item, capacity int, table [][]int) []int {
	// Cuanta espacio tenemos en la mochila y cuales objetos hemos elegido
	remainingCapacity := capacity
	chosen := []int{}

	// De de todos los items veamos cuales fueron elegidos, empezando desde el último item y viendo si fue elegido o no.
	for i := len(items); i > 0; i-- {
		if table[i][remainingCapacity] != table[i-1][remainingCapacity] {
			chosen = append(chosen, i)
			remainingCapacity -= items[i-1].weight
		}
	}

	// Por vanidad devolvemos los items elegidos en orden ascendente.
	for i, j := 0, len(chosen)-1; i < j; i, j = i+1, j-1 {
		chosen[i], chosen[j] = chosen[j], chosen[i]
	}

	return chosen
}
