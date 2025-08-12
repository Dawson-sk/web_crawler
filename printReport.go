package main

import (
	"fmt"
)

func printReport(pages map[string]int, baseURL string) {
	fmt.Printf("=============================\nREPORT for %s\n=============================\n", baseURL)
	
	for page, count := range pages {
		fmt.Printf("Found %v internal links to %v\n", count, page)		
	}
}
