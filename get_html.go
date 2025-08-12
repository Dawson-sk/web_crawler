package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func getHTML(rawURL string) (string, error) {
	res, err := http.Get(rawURL)
	if err != nil {
		return "", fmt.Errorf("Error: %v", err)
	}
	defer res.Body.Close()
	
	if res.StatusCode >= 400 {
		return "", fmt.Errorf("Error")
	}
	
	contentType := res.Header.Get("Content-Type")
	if !strings.Contains(contentType, "text/html") {
		return "", fmt.Errorf("Error: 'Content-Type' is not 'text/html'", contentType)
	}
	
	body, _ := io.ReadAll(res.Body)
	return string(body), nil
}
