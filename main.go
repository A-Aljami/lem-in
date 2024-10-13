package main

import (
	"fmt"
	RUNfunc "lem/tools"
	"log"
	"os"
)

const (
		red   = "\033[31m"
		reset = "\033[0m"
	
		green   = "\033[32m"
		blue    = "\033[34m"
		magenta = "\033[35m"
		cyan    = "\033[36m"
)

var farm RUNfunc.Farm


func main() {
	if len(os.Args) != 2 {
		log.Fatalf("%s\nPlease enter the file name\nERROR: invalid arguments\n[USAGE]: go run . \"FileName.txt\"%s", red, reset)

	}

	farm = RUNfunc.Farm{
		Rooms: make(map[string]RUNfunc.Room),
		Links: make(map[string][]string),
	}

	antNumber, startR, endR, RawData,comment, F := RUNfunc.Parse(os.Args[1])

	allPaths := RUNfunc.FindPathsDFS(startR, endR, F)
	if len(allPaths) == 0 {
		log.Fatalf("%sError: No valid paths found%s", red, reset)
	}
	fmt.Println(cyan, "The comments: \n",reset, comment)

	fmt.Println(green, "\nThe number of ants are:", reset, antNumber)
	fmt.Println(green, "The start room is:", reset, startR)
	fmt.Println(green, "The end room is:", reset, endR)
	fmt.Println(magenta, "\nThe ants colony is: ", reset)
	fmt.Println(RawData)

	filteredPaths := RUNfunc.FilterUniquePaths(allPaths)

	RUNfunc.AntMovement(antNumber, filteredPaths)

}
