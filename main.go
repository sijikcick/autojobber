package main

import (
	"autojobber/fetch"
	"autojobber/qwen"
	"database"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/spf13/cobra"
)

type JobApplicationPayload struct {
	Domain string `json:"domain"`
	HTML   string `json:"html"`
}

var RootCmd = &cobra.Command{
	Use:   "ocr-db",
	Short: "OCR Database CLI",
	Long:  "A command-line interface for interacting with the OCR database.",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func HandleQwenInput(w http.ResponseWriter, r *http.Request) {
	var payload JobApplicationPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Here, send payload to Qwen model (e.g., via a function or external service)
	// Example: callQwenModel(payload.Domain, payload.HTML)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func main() {
	// Initialize the database
	if err := database.InitDB(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize database: %v\n", err)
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

	dataCmd := &cobra.Command{
		Use:   "data",
		Short: "Insert data into the database",
		Long:  "Insert user, project, skill, or progression data into the database.",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Database operations:")
			fmt.Println("  insert-user <name> <email> <phone> <address> <city>")
			fmt.Println("  insert-project <name>")
			fmt.Println("  insert-skill <name>")
			fmt.Println("  insert-progression <user_id> <project_id> <skill_id> <progress>")
		},
	}

	urlCmd := &cobra.Command{
		Use:   "url",
		Short: "Fetch a URL and process it with AI",
		Long:  "Fetch a URL using the AI and store the result in the database.",
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) != 1 {
				fmt.Println("Usage: url <url>")
				return
			}
			rawURL := args[0]
			result, err := fetch.FetchJobApplication(rawURL)
			if err != nil {

				fmt.Printf("Error fetching URL: %v\n", err)
				return
			}
			fmt.Println("Fetched data:", result)
		},
	}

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
		os.Exit(1)
	}
	var payload JobApplicationPayload
	if err := json.Unmarshal([]byte(result), &payload); err != nil {
		fmt.Printf("Error parsing JSON: %v\n", err)
		os.Exit(1)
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
		{Role: "user", Content: payload.HTML},
	}

	rawResp, err := qwen.Chat(cfg, msgs, 0.7, false)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("qwen resp", rawResp)

	// Add subcommands to the root command
	RootCmd.AddCommand(dataCmd)
	RootCmd.AddCommand(urlCmd)

	// Execute the command
	if err := RootCmd.Execute(); err != nil {
		fmt.Println("Error executing command:", err)
	}
}
