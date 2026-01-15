package main

import (
	"go_reloded/internal/go_reloded"
	"os"
	// "fmt"


)

func main(){
	args := os.Args[1:]
	readFile := args[0]
	writeFile := args[1]

	
	go_reloded.Handler(readFile, writeFile)
	
	
}