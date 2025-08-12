package main

import (
	"fmt"
	"net/url"
	"strings"
	
	"golang.org/x/net/html"
)

func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	body, err := html.Parse(strings.NewReader(htmlBody))
	var URLs []string
	if err != nil {
		return nil, fmt.Errorf("Error parsing HTML Body")
	}
	
	for n := range body.Descendants() {
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, a := range n.Attr {
				if a.Key == "href" {
//					"Ju Lee- do the thing"
					basePath, _ := url.Parse(a.Val)
					resolvedURL := baseURL.ResolveReference(basePath)
					URLs = append(URLs, resolvedURL.String())
				}
			}	
		}
	}
		
	return URLs, nil
}

