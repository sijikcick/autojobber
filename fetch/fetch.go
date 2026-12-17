package fetch

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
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

	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	// 2. Navigate and wait for the page to load
	if err := chromedp.Do(ctx,
		chromedp.Navigate(parsed.String()),
		chromedp.WaitReady("body"),
		chromedp.Sleep(1*time.Second),
	); err != nil {
		return "", fmt.Errorf("failed to fetch page: %v", err)
	}
	// 3. Extract and return the HTML
	html, err := chromedp.Run(ctx, chromedp.OuterHTML("html"))
	if err != nil {
		return "", fmt.Errorf("failed to extract html: %v", err)
	}

	db, err := sql.Open("sqlite3", dbFile)
	if err != nil {
		return "", fmt.Errorf("failed to connect to database: %v", err)
	}

	var skill string
	err = db.QueryRow("SELECT skill FROM projects WHERE domain = ?", extractDomain(rawURL)).Scan(&skill)
	if err != nil {
		return "", fmt.Errorf("database query failed: %v", err)
	}
	// Inject skill into HTML (simplified logic)
	updatedHTML := injectSkillIntoHTML(html, skill)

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
