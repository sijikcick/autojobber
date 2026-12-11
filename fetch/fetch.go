package fetch

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

type html_input struct {
}

func FetchJobApplication(domain string) (string, error) {
	// Simple fail if no domain provided
	if domain == "" {
		return "", fmt.Errorf("domain cannot be empty")
	}

	// Construct the URL
	url := fmt.Sprintf("https://%s", domain)
	// Send HTTP request
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to fetch: status code %d", resp.StatusCode)
	}
	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	// Simple match check (replace with actual parsing logic)
	if !strings.Contains(string(body), "job-application") {
		return "", fmt.Errorf("no job application found at %s", url)
	}
	// Return JSON response
	return fmt.Sprintf(`{"domain":"%s","html":"%s"}`, domain, string(body)), nil
}
