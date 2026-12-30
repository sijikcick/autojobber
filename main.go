package main

import (
	"autojobber/fetch"
	"autojobber/qwen"
	"database"
	"database/models"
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

func InsertData() {
	fmt.Println("Inserting data into database...")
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
			if len(args) != 5 {
				fmt.Println("Usage: insert-user <name> <email> <phone> <address> <city>")
				return
			}
			name, email, phone, address, city := args[0], args[1], args[2], args[3], args[4]
			user := models.User{
				Name:    name,
				Email:   email,
				Phone:   phone,
				Address: address,
				City:    city,
			}
			if err := database.Database.Create(&user).Error; err != nil {
				fmt.Printf("Failed to insert user: %v\n", err)
			} else {
				fmt.Printf("User inserted: ID=%d\n", user.ID)
			}
		},
	}
	RootCmd.AddCommand(dataCmd)
	// Execute the command
	if err := RootCmd.Execute(); err != nil {
		fmt.Println("Error executing command:", err)
	}
}

func FetchURL() {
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
	_, err := fmt.Scanln(&domain)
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
	baseURL := "http://localhost:11434"

	cfg := qwen.Config{
		BaseURL: baseURL,
		APIKey:  "http://localhost:11434",
		Model:   "hf.co/Qwen/Qwen3-4B-GGUF:Q6_K",
	}

	msgs := []qwen.Message{
		{Role: "system", Content: "Return only valid JSON."},
		{Role: "user", Content: payload.HTML},
	}
	// Call Chat function with valid messages
	messages := []qwen.Message{{Role: "user", Content: "Test query"}}
	response, err := qwen.Chat(cfg, messages, 0.7, true)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Println("Response:", response)
	}

	rawResp, err := qwen.Chat(cfg, msgs, 0.7, false)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("qwen resp", rawResp)

	// Add subcommands to the root command

	RootCmd.AddCommand(urlCmd)
	// Execute the command
	if err := RootCmd.Execute(); err != nil {
		fmt.Println("Error executing command:", err)
	}

}

func Prompt(message string) string {
	var input string
	fmt.Print(message)
	fmt.Scanln(&input)
	return input
}

func main() {
	fmt.Println("Choose an option:")
	fmt.Println("1. Insert data into database")
	fmt.Println("2. Fetch URL")
	var choice int
	fmt.Scanln(&choice)

	switch choice {
	case 1:
		InsertData()
	case 2:
		FetchURL()
	default:
		fmt.Println("Invalid choice. Please try again.")
	}
}
