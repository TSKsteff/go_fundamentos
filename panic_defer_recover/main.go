package main

import (
	"fmt"
	"os"
)

func ShowText() {
	fmt.Println("finalizando de manipular o arquivo")
}

func main() {
	file, err := os.Create("./your_archive.txt")
	defer file.Close()
	defer ShowText()

	if err != nil {
		panic(err)
	}

	_, err = file.Write([]byte("teste"))
	if err != nil {
		panic(err)
	}
}
