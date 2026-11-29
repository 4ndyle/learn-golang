package main

func bulkSend(numMessages int) float64 {
	var total float64 = 0

	for i := 0.0; i < float64(numMessages); i++ {
		total += 1.0 + (0.01 * i)
	}

	return total
}
