package tables

import (
	"github.com/dshusdock/proxmox_webgui/internal/services/dbservice/mysqlifc"
	"fmt"
)

type PBIs struct {
	Id          	int    		`json:"id"`
	Assignee		string 		`json:"assignee"`
	AssigneeGroup 	string 		`json:"assigneeGroup"`
	Client 			string 		`json:"client"`
	ProblemId 		string 		`json:"problemId"`
	SubmiteDate 	string		`json:"submiteDate"`
	//SubmiteDate 	time.Time		`json:"submiteDate"`
	Status 			string 		`json:"status"`
	Summary 		string 		`json:"summary"`
	LastModified 	string 		`json:"lastModified"`
	//LastModified 	time.Time 		`json:"lastModified"`
}

// InsertPBI inserts a new PBI row into the PBIs table
func InsertPBI(pbi PBIs) (int64, error) {
	db := mysqlifc.Connect2DB("127.0.0.1")
	defer db.Close()

	// Insert a row
	result, err := db.Exec("INSERT INTO PBIs (assignee, assigneeGroup, client, problemId, submiteDate, status, summary, lastModified) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", 
		pbi.Assignee, pbi.AssigneeGroup, pbi.Client, pbi.ProblemId, pbi.SubmiteDate, pbi.Status, pbi.Summary, pbi.LastModified)

	if err != nil {
		return 0, fmt.Errorf("InsertPBI: %v", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("InsertPBI: %v", err)
	}
	return id, nil
}

type Query struct {
	Id 				uint16
	Category 		string
	Created 		string
	Name 			string
	Query 			string
	SubCategory 	string
	Type 			string
	User 			string
	LastModified 	string
}

// InsertQuery inserts a new Query row into the Queries table
func InsertQuery(query Query) (int64, error) {
	db := mysqlifc.Connect2DB("127.0.0.1")
	defer db.Close()

	// Insert a row
	result, err := db.Exec("INSERT INTO Query (category, created, name, query, subCategory, type, user, lastModified) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		query.Category, query.Created, query.Name, query.Query, query.SubCategory, query.Type, query.User, query.LastModified)
	if err != nil {
		return 0, fmt.Errorf("InsertQuery: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("InsertQuery: %v", err)
	}

	return id, nil
}

// GetQuery retrieves a query from the Queries table
func GetQueryBySubCategory(_type string) Query {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Query the database
	row := db.QueryRow("SELECT id, category, created, name, query, subCategory, type, user, lastModified FROM Query WHERE subCategory = ?", _type)

	var qry Query
	err := row.Scan(&qry.Id, &qry.Category, &qry.Created, &qry.Name, &qry.Query, &qry.SubCategory, &qry.Type, &qry.User, &qry.LastModified)
	if err != nil {
		return Query{}
	}
	return qry
}

func GetQueryCountBySubCategory(_type string) int {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Query the database
	var count int
	_= db.QueryRow("SELECT COUNT(*) FROM Query WHERE category like ?", _type).Scan(&count)
	return count
}

func GetAuditCount()  int {
	db := mysqlifc.Connect2DB("")
	defer db.Close()

	// Query the database
	var count int
	_ = db.QueryRow("SELECT COUNT(*) FROM Audit").Scan(&count)
	return count
}



	
//////////////////////////////////////////////////////////////
