package main

import (
	"fmt"
	"rsc.io/quote"
)

func main() {
	fmt.Println("Welcome to CMPS360!")
	fmt.Println("This is my first Go program.")
	fmt.Println()
	fmt.Println("Here is a quote from an external Go library:")
	fmt.Println(quote.Go())
}
