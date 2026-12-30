package main

import (
	"autojobber/fetch"
	"autojobber/qwen"
	"bufio"
	"database"
	"database/models"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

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

var insertCmd = &cobra.Command{
	Use:   "insert",
	Short: "Insert records into the database",
}
var insertDataCmd = &cobra.Command{
	Use:   "data <name> <email> <phone> <address> <city>",
	Short: "Insert user data into the database",
	Args:  cobra.ExactArgs(5),
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return database.InitDB()
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		user := models.User{
			Name:    args[0],
			Email:   args[1],
			Phone:   args[2],
			Address: args[3],
			City:    args[4],
		}
		if err := database.Database.Create(&user).Error; err != nil {
			return fmt.Errorf("failed to insert user: %w", err)
		}
		fmt.Printf("User inserted: ID=%d\n", user.ID)
		return nil
	},
}

func InsertData(reader *bufio.Reader) {
	fmt.Println("Inserting data into database...")
	if err := database.InitDB(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize database: %v\n", err)
		return
	}

	prompt := func(label string) string {
		fmt.Printf("%s: ", label)
		val, _ := reader.ReadString('\n')
		return strings.TrimSpace(val)
	}

	user := models.User{
		Name:    prompt("Name"),
		Email:   prompt("Email"),
		Phone:   prompt("Phone"),
		Address: prompt("Address"),
		City:    prompt("City"),
	}

	if err := database.Database.Create(&user).Error; err != nil {
		fmt.Printf("Failed to insert user: %v\n", err)
		return
	}
	fmt.Printf("User inserted: ID=%d\n", user.ID)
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
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nChoose an option:")
		fmt.Println("1. Insert data into database")
		fmt.Println("2. Fetch URL")
		fmt.Println("3. Your New Module")
		fmt.Println("0. Exit")

		fmt.Print("> ")

		line, _ := reader.ReadString('\n')

		choice := strings.TrimSpace(line)
		switch choice {
		case "1":
			InsertData(reader)
		case "2":
			FetchURL()
		case "4":
			QueryData()
		case "0":
			return
		default:
			fmt.Println("Invalid choice. Please try again.")
		}
	}
}
