package main

func cutRope(prices []int, length int) (revenue []int, firstPiece []int) {
	// TODO: return two slices with length+1 entries each.
	// revenue[n] is the best value you can get from a rope of length n, cut
	// any way you like (or not cut at all). revenue[0] is 0.
	// firstPiece[n] is the length of the first piece in one best way to cut a
	// rope of length n, so the rest of that cut is a best cut of n-firstPiece[n].
	// prices[i] is the price of a piece of length i; prices[0] is not used.
	// Fill revenue from short ropes to long ones: for length n, try every
	// first piece i from 1 to n and keep the best price[i] + revenue[n-i].
	return nil, nil
}

func ropePieces(firstPiece []int, length int) []int {
	// TODO: return the pieces of one best cut of a rope of the given length,
	// in the order you cut them. Cut firstPiece[length], then look up the
	// first piece of what is left, until nothing is left.
	return nil
}
