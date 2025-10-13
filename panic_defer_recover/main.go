package main

import (
	"fmt"
	"os"
)

func ReadFile() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recuperado")
		}
	}()
	_, err := os.Open("./your_archive.txt")
	if err != nil {
		panic("FileNoExist")
	}
}

func main() {

	ReadFile()
	fmt.Println("Fim")
}
