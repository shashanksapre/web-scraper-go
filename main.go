package main

import (
	"fmt"
	"os"

	"github.com/shashanksapre/web-scraper-go/internal"
)

func main() {
	argsWithoutProg := os.Args[1:]

	if len(argsWithoutProg) == 0 {
		fmt.Println("no website provided")
		os.Exit(1)
	}

	if len(argsWithoutProg) > 1 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}

	fmt.Printf("starting crawl of: %s\n", argsWithoutProg[0])

	html, err := internal.GetHTML(argsWithoutProg[0])

	if err != nil {
		fmt.Printf("Error: %v", err)
	}

	println(html)
}
