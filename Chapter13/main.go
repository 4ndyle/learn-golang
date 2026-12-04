package main

func countReports(numSentCh chan int) int {
	var total int = 0
	
	for {
		reportsSent, ok := <-numSentCh

		if !ok {
			break
		}

		total += reportsSent
	}

	return total
}

// don't touch below this line

func sendReports(numBatches int, ch chan int) {
	for i := 0; i < numBatches; i++ {
		numReports := i*23 + 32%17
		ch <- numReports
	}
	close(ch)
}
