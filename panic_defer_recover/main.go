package main

import "os"

func main() {
	_, err := os.Open("your_archive.txt")
	if err != nil {
		panic(err)
	}
}
