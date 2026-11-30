package main

func countConnections(groupSize int) int {
	total := 0

	for i := 1; i < groupSize; i++ {
		total += i
	}	

	return total
}