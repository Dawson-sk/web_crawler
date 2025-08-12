package main

import(
	"fmt"
	"strings"
	"net/url"
)

func normalizeURL(rawURL string) (string, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("Couldnt parse URL: %w", err)
	}

	fullPath := parsedURL.Host + parsedURL.Path
	
	fullPath = strings.ToLower(fullPath)
	
	fullPath = strings.TrimSuffix(fullPath, "/")
	
	return fullPath, nil
}
