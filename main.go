package main

import (
	"autojobber/fetch"
	"autojobber/qwen"
	"database"
	"fmt"
	"log"
	"os"
)

func main() {
	// Initialize the database
	if err := database.InitDB(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize database: %v\n", err)
		os.Exit(1)
	}

	// Execute Cobra CLI commands
	if err := database.RootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to execute CLI commands: %v\n", err)
		os.Exit(1)
	}

	// Extract the underlying *sql.DB to close the GORM v2 connection
	sqlDB, err := database.Database.DB()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to retrieve database instance: %v\n", err)
		os.Exit(1)
	}
	if err := sqlDB.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to close database: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Database closed successfully!")

	var domain string
	fmt.Print("Enter the domain URL (e.g., https://example.com): ")
	_, err = fmt.Scanln(&domain)
	if err != nil {
		fmt.Println("Error reading input:", err)
		os.Exit(1)
	}

	// Pass the domain to fetch.go's function
	result, err := fetch.FetchJobApplication(domain)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}

	//qwen area
	baseURL := os.Getenv("QWEN_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:11434/v1"
	}

	cfg := qwen.Config{
		BaseURL: baseURL,
		APIKey:  os.Getenv("QWEN_API_KEY"),
		Model:   "hf.co/Qwen/Qwen3-4B-GGUF:Q6_K",
	}

	msgs := []qwen.Message{
		{Role: "system", Content: "Return only valid JSON."},
		{Role: "user", Content: "Map name='Alex' to field id='full_name' as JSON."},
	}

	rawResp, err := qwen.Chat(cfg, msgs, 0.7, false)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(rawResp)

}
