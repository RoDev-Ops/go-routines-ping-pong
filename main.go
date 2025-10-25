package main

import "fmt"

func ping(c chan string) {
	c <- "ping"
}

func pong(c chan string) {
	c <- "pong"
}

func main() {
	c1 := make(chan string)
	c2 := make(chan string)

	go ping(c1)
	go pong(c2)

	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-c1:
			fmt.Println(msg1)
		case msg2 := <-c2:
			fmt.Println(msg2)
		}
	}

}