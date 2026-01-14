package main

import (
	"go_reloded/internal/go_reloded"


)

func main(){
	txt := "it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair. Simply add 42 (hex) and 10 (bin) and you will see the result is 68."
	go_reloded.Handler(txt)
	// x := go_reloded.SToi("DFfs34530)")
	// fmt.Print(x)
	
}