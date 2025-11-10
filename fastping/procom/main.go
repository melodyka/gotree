package main

import (
	"fmt"
	"strconv"
)

func main() {
	storageChan := make(chan Product, 10)
	shopChan := make(chan Product, 10)
	exitChan := make(chan bool, 1)
	go Producter(storageChan, 10)
	go Logistics(storageChan, shopChan)
	go Consumer(shopChan, 10, exitChan)
	if <-exitChan {
		return
	}

}

type Product struct {
	Name string
}

func Producter(storageChan chan<- Product, count int) {
	for {
		producer := Product{"商品：" + strconv.Itoa(count)}
		storageChan <- producer
		count--
		fmt.Println("生产了", producer)
		if count < 1 {
			return
		}
	}

}

func Logistics(storageChan <-chan Product, shopChan chan<- Product) {
	for {
		product := <-storageChan
		shopChan <- product
		fmt.Println("运输了", product)
	}
}

func Consumer(shopChan chan<- Product, count int, exitChan chan<- bool) {
	for {
		product := <-shopChan
		fmt.Println("消费了", product)
		count--
		if count < 1 {
			exitChan <- true
			return
		}
	}

}
