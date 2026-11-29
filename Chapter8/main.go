package main

func maxMessages(thresh int) int {
	var cost int = 0
	var total int = 0
	
	for i := 0; cost < thresh; i++ {
		cost += 100 + i

		if cost <= thresh {
			total += 1
		}
	}

	return total
}
