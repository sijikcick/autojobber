package fetch

import (
	"database/sql"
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

const dbFile = "projects.database"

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

	// Initial JSON payload (before database integration)
	out, err := json.Marshal(jobApplicationPayload{
		Domain: parsed.Host,
		HTML:   htmlStr,
	})
	_ = out
	if err != nil {
		return "", err
	}
	// Database integration (after initial processing)
	db, err := sql.Open("sqlite3", dbFile)
	if err != nil {
		return "", fmt.Errorf("failed to connect to database: %v", err)
	}
	defer db.Close()

	var skill string
	err = db.QueryRow("SELECT skill FROM projects WHERE domain = ?", extractDomain(rawURL)).Scan(&skill)
	if err != nil {
		return "", fmt.Errorf("database query failed: %v", err)
	}
	// Inject skill into HTML (simplified logic)
	updatedHTML := injectSkillIntoHTML(htmlStr, skill)

	// Final payload with injected skill
	payload := jobApplicationPayload{
		Domain: extractDomain(rawURL),
		HTML:   updatedHTML,
	}
	rawJSON, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(rawJSON), nil
}

func extractDomain(rawURL string) string {
	parsed, _ := url.Parse(rawURL)
	return parsed.Host
}

func injectSkillIntoHTML(html, skill string) string {
	return strings.Replace(html, "<!-- Skill Placeholder -->", skill, 1)
}
