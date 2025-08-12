package main

import (
	"testing"
	"slices"
	"strings"
)

func TestGetURLsFromHTML(t *testing.T) {
	tests := []struct{
		name		string
		inputURL	string
		inputBody	string
		expected 	[]string
		errorContains	string
	}{
		{
    			name:     "absolute and relative URLs",
   			inputURL: "https://blog.boot.dev",
    			inputBody: `
    				<html>
					<body>
						<a href="/path/one">
							<span>Boot.dev</span>
						</a>
						<a href="https://other.com/path/one">
							<span>Boot.dev</span>
						</a>
					</body>
				</html>
				`,
    			expected: []string{"https://blog.boot.dev/path/one", "https://other.com/path/one"},
		},
		{
			name: "nested attributes",
			inputURL: "https://blog.boot.dev",
			inputBody:`
    				<html>
					<body>
						<div>
							<a href="/path/one">
								<span>Boot.dev</span>
							</a>
						</div>
					</body>
				</html>
				`,
			expected: []string{"https://blog.boot.dev/path/one"},
		},
		{
			name: "no href",
			inputURL: "https://blog.boot.dev",
			inputBody:`
    				<html>
					<body>
						<a>
							<span>Boot.dev</span>
						</a>
					</body>
				</html>
				`,
			expected: nil,
		},
		{
			name: "one href and one no href",
			inputURL: "https://blog.boot.dev",
			inputBody:`
				<html>
					<body>
						<a>
							<span>Boot.dev</span>
						</a>
						<a href="/path/one">
						</a>
					</body>
				</html>
				`,
			expected: []string{"https://blog.boot.dev/path/one"},
		},
		{
			name: "invalid URL",
			inputURL: `:\\badurl`,
			inputBody:`
    				<html>
					<body>
						<a href="/path/one">
							<span>Boot.dev</span>
						</a>
					</body>
				</html>
				`,
			expected: nil,
			errorContains: "couldn't parse baseURL",
		},
	}
	
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := getURLsFromHTML(tc.inputBody, tc.inputURL)
			if err != nil && !strings.Contains(err.Error(), tc.errorContains) {
				t.Errorf("Test %v - '%s' FAIL: expected error: %v, actual error: %v", i, tc.name, tc.errorContains, err)
				return
			} else if err != nil && tc.errorContains == "" {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			} else if err == nil && tc.errorContains != "" {
				t.Errorf("Test %v - '%s' FAIL: expecting error: %v, got none", i, tc.name, tc.errorContains)
				return
			}
			
			if !slices.Equal(actual, tc.expected) {
				t.Errorf("Test %v - '%s' FAIL: expected: %v, actual: %v", i, tc.name, tc.expected, actual)
				return
			} 
		})
	}
}
