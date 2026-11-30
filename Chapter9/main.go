package main

func getMessageCosts(messages []string) []float64 {
	res := []float64{}

	for i := 0; i < len(messages); i++ {
		res = append(res, float64(len(messages[i])) * 0.01)
	}

	return res
}