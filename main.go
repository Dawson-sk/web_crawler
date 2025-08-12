package main

import (
	"log"
	"os"
	"strconv"
)

func main() {
	numberOfArgs := len(os.Args[1:])
	if numberOfArgs < 1 {
		log.Println("no website provided")
		os.Exit(1) 
	} else if numberOfArgs > 3 {
		log.Println("too many arguments provided")
		os.Exit(1)
	} else if numberOfArgs == 1 {
		log.Println("starting crawl of: %v", os.Args[1])
	}
	
	maxConcurrency, err := strconv.Atoi(os.Args[2])
	if err != nil {
		return
	}
	maxPages, err := strconv.Atoi(os.Args[3])
	if err != nil {
		return
	}
	
	cfg, err := configure(os.Args[1], maxConcurrency, maxPages)
	if err != nil {
		log.Printf("Error - configure: %v", err)
		return
	}
	
	cfg.wg.Add(1)
	go cfg.crawlPage(os.Args[1])
	cfg.wg.Wait() 
	
	printReport(cfg.pages, os.Args[1])
}
