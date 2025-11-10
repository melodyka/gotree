package main

import (
	"fmt"
	"sync"
)

var wg sync.WaitGroup

func hello(i int, c chan int) {
	defer wg.Done()
	i++
	c <- i

	fmt.Println("Hello Goroutine!", i, c)
}

func main() {
	//for i := 0; i < 10; i++ {
	send := make(chan int)
	rec := make(chan int)
	s, r := 0, 1
	wg.Add(2)
	fmt.Println("before Go")	//1
	go hello(s, send)	//6 5
	fmt.Println("after Go 1")	//2
	go hello(r, rec)	//5 6
	fmt.Println("after Go 2")	//3
	x, y := <-send, <-rec
	//}

	fmt.Println("before wait")	//4
	wg.Wait()

	fmt.Println("after wait")	//7
	fmt.Println("main goroutine done!", x, y)	//8
	close(send)
}

/*
PS C:\Users\xx\gotree\littlemod> go run '.\the order of go.go'
before Go
after Go 1
after Go 2
before wait
Hello Goroutine! 2 0xc0000126c0
Hello Goroutine! 1 0xc000012660
after wait
main goroutine done! 1 2
*/