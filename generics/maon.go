package main

import (
	"fmt"
)

func main() {

	slice := []int{5, 2, 3, 6, 7}
	slice2 := []string{"5", "2", "3", "6", "k"}
	newInts := reverse(slice)
	newString := reverse(slice2)

	fmt.Println(newInts)
	fmt.Println(newString)
}

type custom interface {
	int | string
}

func reverse[T custom](slice []T) []T {

	newInts := make([]T, len(slice))

	newIntsLen := len(slice) - 1
	for i := 0; i < len(slice); i++ {
		newInts[newIntsLen] = slice[i]
		newIntsLen--
	}
	return newInts
}

/*
func reverse2(slice []string) []string {

	newInts := make([]string, len(slice))

	newIntsLen := len(slice) - 1
	for i := 0; i < len(slice); i++ {
		newInts[newIntsLen] = slice[i]
		newIntsLen--
	}
	return newInts
}
*/
