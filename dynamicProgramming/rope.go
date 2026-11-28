package main

func cutRope(prices []int, length int) (revenue []int, firstPiece []int) {

	revenue = make([]int, length+1)
	firstPiece = make([]int, length+1)

	for n := 1; n <= length; n++ {
		bestRevenue := 0
		bestFirstPiece := 0
		for i := 1; i <= n; i++ {
			if prices[i]+revenue[n-i] > bestRevenue {
				bestRevenue = prices[i] + revenue[n-i]
				bestFirstPiece = i
			}
		}
		revenue[n] = bestRevenue
		firstPiece[n] = bestFirstPiece
	}
	return revenue, firstPiece
}

func ropePieces(firstPiece []int, length int) []int {
	pieces := []int{}
	for length > 0 {
		piece := firstPiece[length]
		pieces = append(pieces, piece)
		length -= piece
	}

	return pieces
}
