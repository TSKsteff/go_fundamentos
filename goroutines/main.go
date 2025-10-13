package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	i := 0
	var m sync.Mutex
	for x := 0; x < 1000; x++ {
		go func() {
			m.Lock()
			i++
			m.Unlock()
		}()
		//go changeNumber(&i, x)
	}
	time.Sleep(time.Second * 5)
	fmt.Println(i)
}

/*
func changeNumber(i *int, newNumber int) {
	*i = newNumber
}*/
