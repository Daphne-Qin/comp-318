package main

import (
	"comp318/lines/countlines"
	"fmt"
	"flag"
)

func main() {
	filePtr := flag.String("f", "go.mod", "the name of the file")
	flag.Parse()
	result, err := countlines.Count(filePtr)
	if err == nil {
		fmt.Println(result)
	}
}