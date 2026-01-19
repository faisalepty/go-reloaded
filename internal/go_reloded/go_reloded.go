package go_reloded

import (
	"math"
	"strings"
	"slices"

	"strconv"
	"os"
	)



func Handler(readFile, writeFile string) {
	str := handleFiles(readFile, "", "r")
	strs := strings.Fields(str)
	for ind, st := range strs{
		if st == "(cap)" {

			HanldeCap(strs, 0, ind-1)
			strs = slices.Delete(strs, ind, ind+1)	

		} else if st == "(cap," {

			turns := sToi(strs[ind+1])
			curr_ind := ind - 1			
			HanldeCap(strs, turns, curr_ind)		
			strs = slices.Delete(strs, ind, ind+2)
			
		} else if st == "(up)" {
			HanldeUp(strs, 0, ind-1)
			strs = slices.Delete(strs, ind, ind+1)
			

		} else if st == "(up," {
			turns := sToi(strs[ind+1])
			curr_ind := ind - 1			
			HanldeUp(strs, turns, curr_ind)		
			strs = slices.Delete(strs, ind, ind+2)
		} else if st == "(low)" {
			HanldeLow(strs, 0, ind-1)
			strs = slices.Delete(strs, ind, ind+1)
		} else if st == "(low," {
			turns := sToi(strs[ind+1])
			curr_ind := ind - 1			
			HanldeLow(strs, turns, curr_ind)		
			strs = slices.Delete(strs, ind, ind+2)
		} else if st == "(bin)" {
			BinToDec(strs, ind-1)
			strs = slices.Delete(strs, ind, ind+1)
		} else if st == "(hex)" {
			HexToDec(strs, ind-1)
			strs = slices.Delete(strs, ind, ind+1)
		} else if st == "a" && strings.ContainsAny(string(strs[ind+1][0]), "aeiouh") {
			strs[ind] = "an"

		}
	}
	data := handlePunctuations(strs)
	handleFiles(writeFile, data, "w")
}

func handleFiles(file string, data string, mode string) string {
	if mode == "r" {
		data, err := os.ReadFile(file)
		if err != nil{
			panic(err)
		}
		text := string(data)
		return text
	}else {
		bytes := []byte(data)
		os.WriteFile(file, bytes, 0664)
		return ""
	}
}


func handlePunctuations(strs []string) string {
	// str := string(strs)
	fStr := ""
	isSQuote := false	
	for ind, str := range strs {
		isPunc := false
		for _, ch := range str {
				if strings.ContainsAny(string(ch), ".!?,:;") {
					isPunc = true
					fStr = strings.TrimSpace(fStr)
					fStr += string(ch)
					if ind < len(strs)-1{
						 fStr += " "
					}
					
				}else if strings.Contains(string(ch), "'") && !isSQuote {
					isSQuote = true
					isPunc = true
					fStr += string(ch)
				} else if strings.Contains(string(ch), "'") && isSQuote {
					fStr = strings.TrimSpace(fStr)
					fStr += string(ch)
					isSQuote = false
				}else {
					isPunc = false
					fStr += string(ch)
				}
			}
	
			if !isPunc && ind < len(strs)-1{
				fStr +=" "
			}

	}
	return fStr
}


func HexToDec(strs []string, ind int) {
	hex := strs[ind]
	dec := 0
	hex_map := "123456789abcdef"
	hex_ind := 0
	for i := (len(hex) - 1); i >= 0; i-- {
		for ind, ch := range hex_map {
			if rune(hex[i]) == ch {
				dec += (ind + 1) * int((math.Pow(16, float64(hex_ind))))
				}
		}
		hex_ind++
	}
	decS := strconv.Itoa(dec)
	strs[ind] =decS
}

func BinToDec(strs []string, ind int) {
	bin := strs[ind]
	dec := 0
	bit_ind := 0
	for i := len(bin) - 1; i >= 0; i-- {
		if bin[i] == '1' {
			dec += int(math.Pow(2, float64(bit_ind)))
		}
		bit_ind++
	}
	decS := strconv.Itoa(dec)
	strs[ind] =decS
}

func HanldeCap(strs []string, turns int, curr_ind int) {
	if turns == 0 {
		strs[curr_ind] = string((strs[curr_ind][0] - 'a') + 'A') + strs[curr_ind][1:]
	} else {
		for turns > 0{
			if rune(strs[curr_ind][0]) >= 'a' && rune(strs[curr_ind][0]) <= 'z' {

			
			strs[curr_ind] = string((strs[curr_ind][0] - 'a') + 'A') + strs[curr_ind][1:]
			
			}
			turns-- 
			curr_ind--
		}
	}
}

func HanldeUp(strs []string, turns int, curr_ind int) {
	if turns == 0 {
		strs[curr_ind] = string((strs[curr_ind][0] - 'a') + 'A') + strs[curr_ind][1:]
	} else {
		for turns > 0 {
			r := []rune(strs[curr_ind])
			for i, ch := range r {
				if ch >= 'a' && ch <= 'z' {
					r[i] = (ch - 'a') + 'A'
				}
			}
			strs[curr_ind] = string(r)
			turns-- 
			curr_ind--
		}
	}
}

func HanldeLow(strs []string, turns int, curr_ind int) {
	if turns == 0 {
		strs[curr_ind] = string((strs[curr_ind][0] - 'a') + 'A') + strs[curr_ind][1:]
	} else {
		for turns > 0 {
			r := []rune(strs[curr_ind])
			for i, ch := range r {
				if ch >= 'A' && ch <= 'Z' {
					r[i] = (ch - 'A') + 'a'
				}
			}
			strs[curr_ind] = string(r)
			turns-- 
			curr_ind--
		}
	}
}

func sToi(str string) int {
	in := 0
	for _, ch := range str {
		if ch >= '0' && ch <= '9'{
			in = (in * 10) + int((ch - '0'))
		}
	}
	return in
	
}