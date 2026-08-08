package tables

import (
	"github.com/dshusdock/proxmox_webgui/internal/services/dbservice/mysqlifc"
	"fmt"
	"log/slog"
)

type TBL_MultiDBQueries struct {
	ID        int
}

func NewIFC_MultiDBQueries() *TBL_MultiDBQueries {
	return &TBL_MultiDBQueries{
		ID: 0,
	}
}

type MultiDBQueries struct {
	QueryName        	string
	QueryDesc        	string
	SqlString  			string
	Status 				string
	UserName			string
	JobID				string
}

func NewMultiDBQueries() MultiDBQueries {
	return MultiDBQueries{
		QueryName: 			"",
		QueryDesc: 			"",
		SqlString: 			"",
		Status:  			"",
		UserName:  			"",
		JobID:   			"",
	}
}

func (m *TBL_MultiDBQueries) InsertMultiDBQuery(item MultiDBQueries) error {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Insert a row
	_, err := db.Exec("INSERT INTO MultiDBQuery (queryName, queryDesc, sqlString, job_status, userID, job_id) VALUES (?, ?, ?, ?, ?, ?)",
		item.QueryName, item.QueryDesc, item.SqlString, item.Status, item.UserName, item.JobID)
	if err != nil {
		return fmt.Errorf("InsertMultiDBQuery: %v", err)
	}
	return nil
}

func (m *TBL_MultiDBQueries) DeleteMultiDBQuery(id string) error {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Delete the row
	_, err := db.Exec("DELETE FROM MultiDBQuery WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("DeleteMultiDBQuery: %v", err)
	}
	return nil
}

func (m *TBL_MultiDBQueries) GetMultiDBQueries() []MultiDBQueries {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	rows, err := db.Query("SELECT queryName, queryDesc, sqlString, job_status, userID, job_id FROM MultiDBQuery")
	if err != nil {
		slog.Error("[getMultiDBQueries]: Error querying multi DB queries", "Error", err)
		return nil
	}
	defer rows.Close()

	var items []MultiDBQueries
	for rows.Next() {
		var item MultiDBQueries
		err := rows.Scan(&item.QueryName, &item.QueryDesc, &item.SqlString, &item.Status, &item.UserName, &item.JobID)
		if err != nil {
			slog.Error("[getMultiDBQueries]: Error scanning row", "Error", err)
			return nil
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		slog.Error("[getMultiDBQueries]: Error after scanning rows", "Error", err)
		return nil
	}

	return items
}


