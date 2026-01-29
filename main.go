package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const storageFile = "passwords.json"

// PasswordStore holds the key-value pairs for passwords
type PasswordStore map[string]string

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=================================")
	fmt.Println("   Password Manager CLI")
	fmt.Println("=================================")

	for {
		fmt.Println("\nOptions:")
		fmt.Println("  1. Add a password")
		fmt.Println("  2. View a password")
		fmt.Println("  3. List all keys")
		fmt.Println("  4. Exit")
		fmt.Print("\nEnter your choice (1-4): ")

		choice, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			continue
		}
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			addPassword(reader)
		case "2":
			viewPassword(reader)
		case "3":
			listKeys()
		case "4":
			fmt.Println("Goodbye!")
			os.Exit(0)
		default:
			fmt.Println("Invalid choice. Please enter 1, 2, 3, or 4.")
		}
	}
}

func addPassword(reader *bufio.Reader) {
	fmt.Print("Enter key (name/identifier): ")
	key, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading key:", err)
		return
	}
	key = strings.TrimSpace(key)

	if key == "" {
		fmt.Println("Key cannot be empty.")
		return
	}

	fmt.Print("Enter password/secret: ")
	password, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading password:", err)
		return
	}
	password = strings.TrimSpace(password)

	if password == "" {
		fmt.Println("Password cannot be empty.")
		return
	}

	store := loadStore()
	store[key] = password

	if err := saveStore(store); err != nil {
		fmt.Println("Error saving password:", err)
		return
	}

	fmt.Printf("Password for '%s' saved successfully!\n", key)
}

func viewPassword(reader *bufio.Reader) {
	fmt.Print("Enter key to retrieve: ")
	key, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading key:", err)
		return
	}
	key = strings.TrimSpace(key)

	if key == "" {
		fmt.Println("Key cannot be empty.")
		return
	}

	store := loadStore()
	password, exists := store[key]

	if !exists {
		fmt.Printf("No password found for key '%s'.\n", key)
		return
	}

	fmt.Printf("Password for '%s': %s\n", key, password)
}

func listKeys() {
	store := loadStore()

	if len(store) == 0 {
		fmt.Println("No passwords stored yet.")
		return
	}

	fmt.Println("\nStored keys:")
	for key := range store {
		fmt.Printf("  - %s\n", key)
	}
}

func loadStore() PasswordStore {
	store := make(PasswordStore)

	data, err := os.ReadFile(storageFile)
	if err != nil {
		// File doesn't exist yet, return empty store
		return store
	}

	if err := json.Unmarshal(data, &store); err != nil {
		fmt.Println("Warning: Could not parse storage file, starting fresh.")
		return make(PasswordStore)
	}

	return store
}

func saveStore(store PasswordStore) error {
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(storageFile, data, 0600)
}
