package main

import (
	"log"
	"net/url"
	
//	"golang.org/x/net/html"
)

func (cfg *config) crawlPage(rawCurrentURL string) {
	cfg.concurrencyControl <- struct{}{}
	defer func() {
		<-cfg.concurrencyControl
		cfg.wg.Done()
	}()
	
	cfg.mu.Lock()
	if len(cfg.pages) >= cfg.maxPages {
		cfg.mu.Unlock()
		return
	}
	cfg.mu.Unlock()

	currentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		log.Println("Error parsing current url", rawCurrentURL)
		return
	}
	
	// if rawCurrentURL does not have the rawBaseURL, return
	if currentURL.Host != cfg.baseURL.Host {
		return
	}

	// normalize rawCurrentURL
	normalized, err := normalizeURL(rawCurrentURL)
	if err != nil {
		log.Println("Error normalizing url", err)
		return
	}
	
	if isFirst := cfg.addPage(normalized); !isFirst {
		return
	}
	
	// get the html from current url and add a print statement
	log.Println(rawCurrentURL)
	body, err := getHTML(rawCurrentURL)
	if err != nil {
		log.Println("Error getting HTML", err)
		return
	}
	
	// get all urls from html body
	urls, err := getURLsFromHTML(body, cfg.baseURL)
	if err != nil {
		log.Println("Error getting urls from HTML", err)
		return
	}
	
	// recursively call crawlPage to crawl every url on the page	
	for _, url := range urls {
		cfg.wg.Add(1)
		go cfg.crawlPage(url)
	}	
}
