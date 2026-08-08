package tables

import (
	"github.com/dshusdock/proxmox_webgui/internal/services/dbservice/mysqlifc"
	"github.com/dshusdock/proxmox_webgui/internal/services/utilitysvc"
	"fmt"
	"log/slog"
)


type UserData struct {
	FirstName string
	LastName string
	Email string
	Username string
	Password []byte
}

// InsertUser inserts a new User row into the Users table
func InsertUserInfo(user UserData) error {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Insert a row
	_, err := db.Exec("INSERT INTO UserInfo (firstname, lastname, email, username, password) VALUES (?, ?, ?, ?, ?)",
		user.FirstName, user.LastName, user.Email, user.Username, user.Password)
	if err != nil {
		return fmt.Errorf("InsertUser: %v", err)
	}
	return nil
}

// GetUserInfo retrieves a user's information from the Users table
func GetUserInfo(username string) (UserData, error) {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Query the database
	row := db.QueryRow("SELECT firstName, lastName, email, username, password FROM UserInfo WHERE username = ?", username)

	var user UserData
	err := row.Scan(&user.FirstName, &user.LastName, &user.Email, &user.Username, &user.Password)
	if err != nil {
		return UserData{}, fmt.Errorf("GetUserInfo: %v", err)
	}
	return user, nil
}

// UpdateUserInfo updates a user's information in the Users table
func UpdateUserInfo(user UserData) error {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Update the row
	_, err := db.Exec("UPDATE UserInfo SET firstName = ?, lastName = ?, email = ?, password = ? WHERE username = ?",
		user.FirstName, user.LastName, user.Email, user.Password, user.Username)
	if err != nil {
		return fmt.Errorf("UpdateUserInfo: %v", err)
	}
	return nil
}	

// DeleteUserInfo deletes a user's information from the Users table
func DeleteUserInfo(username string) error {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Delete the row
	_, err := db.Exec("DELETE FROM UserInfo WHERE username = ?", username)
	if err != nil {
		return fmt.Errorf("DeleteUserInfo: %v", err)
	}
	return nil
}

// validateUserInfo checks if the user's information is valid
func Check4Username(username string) bool {
	db := mysqlifc.Connect2DB("")
	defer db.Close()
	var user string

	// Query the database
	row := db.QueryRow("SELECT username FROM UserInfo WHERE username = ?", username)

	err := row.Scan(&user)
	if err != nil {
		return false
	} 
	if user != username {
		return false
	}
	return true
}

func ValidatePassword(username string, password string) bool {
	db := mysqlifc.Connect2DB("")
	defer db.Close()
	var pass string

	// Query the database
	row := db.QueryRow("SELECT password FROM UserInfo WHERE username = ?", username)

	err := row.Scan(&pass)
	if err != nil {
		return false
	} 
	pw, _ := utilitysvc.DecryptValue([]byte(pass))
	return pw == password
}

func GetUserIDByUsername(username string) (int, error) {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	var userID int
	query := "SELECT id FROM UserInfo WHERE username = ? LIMIT 1"

	err := db.QueryRow(query, username).Scan(&userID)
	if err != nil {
		return 0, err
	}

	return userID, nil
}

func GetUsernameByUserID(userID int) string {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	var username string
	query := "SELECT username FROM UserInfo WHERE id = ? LIMIT 1"

	err := db.QueryRow(query, userID).Scan(&username)
	if err != nil {
		return ""
	}

	return username
}

func GetAllUserIds() []int {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	rows, err := db.Query("SELECT id FROM UserInfo")
	if err != nil {
		slog.Error("[GetAllUserIds]: Error querying user ids", "Error", err)
		return nil
	}
	defer rows.Close()

	var userIds []int
	for rows.Next() {
		var userId int
		err := rows.Scan(&userId)
		if err != nil {
			slog.Error("[GetAllUserIds]: Error scanning row", "Error", err)
			return nil
		}
		userIds = append(userIds, userId)
	}
	if err := rows.Err(); err != nil {
		slog.Error("[GetAllUserIds]: Error after scanning rows", "Error", err)
		return nil
	}

	return userIds
}