package fetch

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type html_input struct {
}

const maxBodyBytes = 5 << 20 // 5MB

type jobApplicationPayload struct {
	Domain string `json:"domain"`
	HTML   string `json:"html"`
}

func FetchJobApplication(rawURL string) (string, error) {
	if strings.TrimSpace(rawURL) == "" {
		return "", fmt.Errorf("domain cannot be empty")
	}

	if !strings.Contains(rawURL, "://") {
		rawURL = "https://" + rawURL
	}

	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", fmt.Errorf("invalid URL: %s", rawURL)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(parsed.String())
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to fetch: status code %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return "", err
	}

	htmlStr := string(body)
	if !strings.Contains(htmlStr, "job-application") {
		return "", fmt.Errorf("no job application found at %s", parsed.String())
	}

	out, err := json.Marshal(jobApplicationPayload{
		Domain: parsed.Host,
		HTML:   htmlStr,
	})
	if err != nil {
		return "", err
	}

	return string(out), nil
}
