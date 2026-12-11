package main

import (
	"autojobber/fetch"
	"database"
	"fmt"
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

	result, err := fetch.FetchJobApplication("example.com")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}
}
