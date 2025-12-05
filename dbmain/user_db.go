package dbmain

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"strings"
)

// Define the User struct that matches your JSON structure
type User struct {
	Number    string `json:"number"`
	NumberJID string `json:"number_jid"`
	IsAdmin   bool   `json:"is_admin"`
	Poin      int    `json:"poin"`
}

// Load users from a JSON file
func LoadUsers(filename string) ([]User, error) {
	file, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var users []User
	err = json.Unmarshal(file, &users)
	if err != nil {
		return nil, err
	}

	return users, nil
}

// Save users to a JSON file
func SaveUsers(filename string, users []User) error {
	data, err := json.MarshalIndent(users, "", "  ")
	if err != nil {
		return err
	}

	return ioutil.WriteFile(filename, data, 0644)
}

// Add a new user
func AddUser(filename string, newUser User) error {
	users, err := LoadUsers(filename)
	if err != nil {
		return err
	}

	users = append(users, newUser)
	return SaveUsers(filename, users)
}

// Function to delete a user by their phone number
func DeleteUserByNumber(filename string, number string) error {
	users, err := LoadUsers(filename)
	if err != nil {
		return err
	}

	// Find the user by number and delete them
	for i, user := range users {
		if user.Number == number {
			// Remove the user from the slice
			users = append(users[:i], users[i+1:]...)
			fmt.Printf("Deleted user with number: %s\n", number)
			// Save the updated list back to the JSON file
			return SaveUsers(filename, users)
		}
	}

	return errors.New("user not found")
}

// Search user by phone number
func SearchUserByNumber(filename string, number string) (*User, error) {
	users, err := LoadUsers(filename)
	if err != nil {
		return nil, err
	}

	for _, user := range users {
		if user.Number == number {
			return &user, nil
		}
	}

	return nil, errors.New("user not found")
}

// Search user by phone number JID
func SearchUserByNumberJID(filename string, number string) (*User, error) {
	users, err := LoadUsers(filename)
	if err != nil {
		return nil, err
	}

	for _, user := range users {
		if user.NumberJID == number {
			return &user, nil
		}
	}

	return nil, errors.New("user not found")
}

// Function to return all users as a formatted string
func ShowAllUsers(filename string) (string, error) {
	users, err := LoadUsers(filename)
	if err != nil {
		return "", err
	}

	var result strings.Builder

	result.WriteString("All users:\n")
	for _, user := range users {
		if user.IsAdmin {
			result.WriteString(fmt.Sprintf("- %s (admin)\n", user.Number))
		} else {
			result.WriteString(fmt.Sprintf("- %s\n", user.Number))
		}
	}

	return result.String(), nil
}
