package tables

import (
	"github.com/dshusdock/proxmox_webgui/internal/services/dbservice/mysqlifc"
	"fmt"
)

type TBL_UserMenuDefaultMap struct {
	ID        int
}

func NewIFC_UserMenuDefaultMap() *TBL_UserMenuDefaultMap {
	return &TBL_UserMenuDefaultMap{
		ID: 0,
	}
}

type UserMenuDefaultMap struct {	
	UserID    int
	MenuItemsID int
}

func NewUserMenuDefaultMap() UserMenuDefaultMap {
	return UserMenuDefaultMap{
		UserID:    0,
		MenuItemsID: 0,
	}
}

func (m *TBL_UserMenuDefaultMap) InsertUserMenuDefaultItem(item UserMenuDefaultMap) error {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Insert a row
	_, err := db.Exec("INSERT INTO UserMenuDefaultMap (userid, menuItemsID) VALUES (?, ?)",
		item.UserID, item.MenuItemsID)
	if err != nil {
		return fmt.Errorf("InsertUserMenuDefaultItem: %v", err)
	}
	return nil
}

func (m *TBL_UserMenuDefaultMap) DeleteUserMenuDefaultItem(item UserMenuDefaultMap) error {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Delete a row
	_, err := db.Exec("DELETE FROM UserMenuDefaultMap WHERE userid = ? AND menuItemsID = ?",
		item.UserID, item.MenuItemsID)
	if err != nil {
		return fmt.Errorf("DeleteUserMenuDefaultItem: %v", err)
	}
	return nil
}

// Check the UserMenuDefaultMap table for an entry matching the given userID and menuItemsID
func (m *TBL_UserMenuDefaultMap) CheckUserMenuDefaultItemExists(userID int, menuItemsID int) bool {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM UserMenuDefaultMap WHERE userid = ? AND menuItemsID = ?", userID, menuItemsID).Scan(&count)
	if err != nil {
		return false
	}
	return count > 0
}
	


