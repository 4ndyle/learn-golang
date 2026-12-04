package main

func addEmailsToQueue(emails []string) chan string {
	queue := make(chan string, len(emails))

	for _, currEmail := range emails {
		queue <- currEmail
	}

	return queue
}