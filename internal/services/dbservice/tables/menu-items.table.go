package tables

import (
	"github.com/dshusdock/proxmox_webgui/internal/services/dbservice/mysqlifc"
	"fmt"
	"log"
	"log/slog"
)

type TBL_MenuItems struct {
	ID        int
}

func NewIFC_MenuItems() *TBL_MenuItems {
	return &TBL_MenuItems{
		ID: 0,
	}
}

type MenuItem struct {
	ID        int
	Category  string
	Label     string
	Name      string
	Enabled   bool
	UserID    int
	SQLString string
}

func NewMenuItem() MenuItem {
	return MenuItem{
		ID:        0,
		Category:  "",
		Label:     "",
		Name:      "",
		Enabled:   true,
		UserID:    0,
		SQLString: "",
	}
}

func (m *TBL_MenuItems) GetCategories() ([]string, error) {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	rows, err := db.Query("SELECT DISTINCT Category FROM MenuItems")
	if err != nil {
		slog.Error("[ GetCategories]: Error querying menu table categories", "Error", err)
		return nil, fmt.Errorf(" GetCategories: %v", err)
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var category string
		err := rows.Scan(&category)
		if err != nil {
			slog.Error("[ GetCategories]: Error scanning row", "Error", err)
			return nil, fmt.Errorf(" GetCategories: %v", err)
		}
		categories = append(categories, category)
	}
	if err := rows.Err(); err != nil {
		slog.Error("[ GetCategories]: Error after scanning rows", "Error", err)
		return nil, fmt.Errorf(" GetCategories: %v", err)
	}

	return categories, nil
}

func (m *TBL_MenuItems) GetCategoriesByUserID(userID int) ([]string, error) {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	rows, err := db.Query("SELECT DISTINCT Category FROM MenuItems WHERE userid = ?", userID)
	if err != nil {
		slog.Error("[ GetCategoriesByUserID]: Error querying menu table categories", "Error", err)
		return nil, fmt.Errorf(" GetCategoriesByUserID: %v", err)
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var category string
		err := rows.Scan(&category)
		if err != nil {
			slog.Error("[ GetCategories]: Error scanning row", "Error", err)
			return nil, fmt.Errorf(" GetCategories: %v", err)
		}
		categories = append(categories, category)
	}
	if err := rows.Err(); err != nil {
		slog.Error("[ GetCategories]: Error after scanning rows", "Error", err)
		return nil, fmt.Errorf(" GetCategories: %v", err)
	}

	return categories, nil
}

func (m *TBL_MenuItems) GetItemsByCategory(category string) ([]MenuItem, error) {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	rows, err := db.Query("SELECT id, label, name, enabled, userid FROM MenuItems WHERE category = ?", category)
	if err != nil {
		slog.Error("[ GetItemsByCategory]: Error querying menu items", "Error", err)
		return nil, fmt.Errorf(" GetItemsByCategory: %v", err)
	}
	defer rows.Close()

	var items []MenuItem
	for rows.Next() {
		item := NewMenuItem()
		err := rows.Scan(&item.ID, &item.Label, &item.Name, &item.Enabled, &item.UserID)
		if err != nil {
			slog.Error("[ GetItemsByCategory]: Error scanning row", "Error", err)
			return nil, fmt.Errorf(" GetItemsByCategory: %v", err)
		}
		item.Category = category
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		slog.Error("[ GetItemsByCategory]: Error after scanning rows", "Error", err)
		return nil, fmt.Errorf(" GetItemsByCategory: %v", err)
	}

	return items, nil
}

func (m *TBL_MenuItems) GetMenuItemsSqlByLabel(label string) (string, error) {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Query the database
	row := db.QueryRow("SELECT sqlString FROM MenuItems WHERE label = ?", label)

	var sql string
	err := row.Scan(&sql)
	if err != nil {
		slog.Error("[GetMenuItemsSqlByLabel]: Error scanning row", "Error", err)
		return "", fmt.Errorf("GetMenuItemsSqlByLabel: %v", err)
	}
	return sql, nil

}

func (m *TBL_MenuItems) GetIdByLabel(label string) (string, error) {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Query the database
	row := db.QueryRow("SELECT id FROM MenuItems WHERE label = ?", label)

	var sql string
	err := row.Scan(&sql)
	if err != nil {
		slog.Error("[GetIdByLabel]: Error scanning row", "Error", err)
		return "", fmt.Errorf("GetIdByLabel: %v", err)
	}
	return sql, nil

}

func (m *TBL_MenuItems) GetUserByLabel(label string) (int, error) {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Query the database
	row := db.QueryRow("SELECT userid FROM MenuItems WHERE label = ?", label)

	var uid int
	err := row.Scan(&uid)
	if err != nil {
		slog.Error("[GetUserByLabel]: Error scanning row", "Error", err)
		return 0, fmt.Errorf("GetUserByLabel: %v", err)
	}
	return uid, nil

}

func (m *TBL_MenuItems) GetItemsByUserID(userID int) ([]MenuItem, error) {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	rows, err := db.Query("SELECT id, label, name, enabled, userid, category, sqlString FROM MenuItems WHERE userid = ? order by category", userID)
	if err != nil {
		slog.Error("[GetMenuItemsByUserID]: Error querying menu items", "Error", err)
		return nil, fmt.Errorf("GetMenuItemsByUserID: %v", err)
	}
	defer rows.Close()

	var items []MenuItem
	for rows.Next() {
		item := NewMenuItem()
		err := rows.Scan(&item.ID, &item.Label, &item.Name, &item.Enabled, &item.UserID, &item.Category, &item.SQLString)
		if err != nil {
			slog.Error("[GetMenuItemsByUserID]: Error scanning row", "Error", err)
			return nil, fmt.Errorf("GetMenuItemsByUserID: %v", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		slog.Error("[GetMenuItemsByUserID]: Error after scanning rows", "Error", err)
		return nil, fmt.Errorf("GetMenuItemsByUserID: %v", err)
	}

	return items, nil
}

func (m *TBL_MenuItems) UpdateItem(item MenuItem) error {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Update the row
	_, err := db.Exec("UPDATE MenuItems SET label = ?, enabled = ?, userid = ?, category = ?, sqlString = ? WHERE id = ?",
		item.Label, item.Enabled, item.UserID, item.Category, item.SQLString, item.ID)
	if err != nil {
		return fmt.Errorf("UpdateMenuItem: %v", err)
	}
	return nil
}

func (m *TBL_MenuItems) InsertMenuItem(item MenuItem) error {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Insert a row
	_, err := db.Exec("INSERT INTO MenuItems (label, enabled, userid, category, sqlString, name, tableName) VALUES (?, ?, ?, ?, ?, ?, ?)",
		item.Label, item.Enabled, item.UserID, item.Category, item.SQLString, item.Name, "")
	if err != nil {
		return fmt.Errorf("InsertMenuItem: %v", err)
	}
	return nil
}

func (m *TBL_MenuItems) DeleteMenuItem(id int) error {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Delete the row
	_, err := db.Exec("DELETE FROM MenuItems WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("DeleteMenuItem: %v", err)
	}
	return nil
}

func (m *TBL_MenuItems) GetItems() []int {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	rows, err := db.Query("SELECT id FROM MenuItems")
	if err != nil {
		slog.Error("[getMenuItems]: Error querying menu items", "Error", err)
		return nil
	}
	defer rows.Close()

	var items []int
	for rows.Next() {
		var id int
		err := rows.Scan(&id)
		if err != nil {
			slog.Error("[getMenuItems]: Error scanning row", "Error", err)
			return nil
		}
		items = append(items, id)
	}
	if err := rows.Err(); err != nil {
		slog.Error("[getMenuItems]: Error after scanning rows", "Error", err)
		return nil
	}

	return items
}

// Get the default items for a particular user
func (m *TBL_MenuItems) GetDefaultItemsByUserID(userID int) ([]MenuItem, error) {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	query := `
		SELECT mi.id, mi.label, mi.name, mi.enabled, mi.userid, mi.category, mi.sqlString
		FROM MenuItems mi
		JOIN UserMenuDefaultMap umdm ON mi.id = umdm.menuItemsID
		WHERE umdm.userid = ?
		ORDER BY mi.category
	`

	rows, err := db.Query(query, userID)
	if err != nil {
		slog.Error("[GetDefaultItemsByUserID]: Error querying default menu items", "Error", err)
		return nil, fmt.Errorf("GetDefaultItemsByUserID: %v", err)
	}
	defer rows.Close()

	var items []MenuItem
	for rows.Next() {
		item := NewMenuItem()
		err := rows.Scan(&item.ID, &item.Label, &item.Name, &item.Enabled, &item.UserID, &item.Category, &item.SQLString)
		if err != nil {
			slog.Error("[GetDefaultItemsByUserID]: Error scanning row", "Error", err)
			return nil, fmt.Errorf("GetDefaultItemsByUserID: %v", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		slog.Error("[GetDefaultItemsByUserID]: Error after scanning rows", "Error", err)
		return nil, fmt.Errorf("GetDefaultItemsByUserID: %v", err)
	}

	return items, nil
}

func (m *TBL_MenuItems) GetAllItemsByUserID(userID int) ([]MenuItem, error) {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	defUid, err := GetUserIDByUsername("default")
	if err != nil {
		log.Println("[getDefaultUserID] - Error fetching default user ID:", err)
		return nil, err
	}
	
	defItems, error := NewIFC_MenuItems().GetItemsByUserID(defUid)
	if error != nil {
		log.Println("[] - Error fetching menu items:", error)
		return nil, nil
	}

	// Iterate through the defItems and check to see if there is a item in the UserMenuDefaultMap table
	// that matches the userID and menuItemsID. If there is a match then set the Enabled field to false
	for i := range defItems {
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM UserMenuDefaultMap WHERE userid = ? AND menuItemsID = ?", userID, defItems[i].ID).Scan(&count)
		if err != nil {
			slog.Error("[GetAllItemsByUserID]: Error querying UserMenuDefaultMap", "Error", err)
			return nil, fmt.Errorf("GetAllItemsByUserID: %v", err)
		}
		if count > 0 {
			defItems[i].Enabled = false
		} else {
			defItems[i].Enabled = true
		}
	}


	items, error := NewIFC_MenuItems().GetItemsByUserID(userID)
	if error != nil {
		log.Println("[] - Error fetching menu items:", error)
		return nil, err
	}
	
	// Combine the two slices
	allItems := append(defItems, items...)

	return allItems, nil

}

// Get the item by userID and label
func (m *TBL_MenuItems) GetItemByUserIDAndLabel(userID int, label string) (MenuItem, error) {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	var item MenuItem
	err := db.QueryRow("SELECT id, label, name, enabled, userid, category, sqlString FROM MenuItems WHERE userid = ? AND label = ?", userID, label).
		Scan(&item.ID, &item.Label, &item.Name, &item.Enabled, &item.UserID, &item.Category, &item.SQLString)
	if err != nil {
		slog.Error("[GetItemByUserIDAndLabel]: Error querying menu item", "Error", err)
		return MenuItem{}, fmt.Errorf("GetItemByUserIDAndLabel: %v", err)
	}

	return item, nil
}






