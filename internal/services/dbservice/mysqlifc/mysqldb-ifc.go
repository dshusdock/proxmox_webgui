package mysqlifc

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"reflect"
	con "github.com/dshusdock/proxmox_webgui/internal/constants"
	"github.com/go-sql-driver/mysql"
)

// AppDB is the interface that wraps the basic methods for the database

func Connect2DB(ip string) *sql.DB {
	// temporary default value
	if ip == "" {
		//slog.Debug("No IP provided, using mysqldb-service")
		// ip = "	"
		ip = "localhost"
	}
	dbn := "udu"

	dbStr := fmt.Sprintf("root:my-secret-pw@tcp(%s:3306)/%s?multiStatements=true", ip, dbn)
	db, err := sql.Open("mysql", dbStr)
	if err != nil {
		log.Fatal(err)
	}
	
	return db
}


func Connect2DBwithConfig(ip string) *sql.DB {	
	var db *sql.DB
	cfg := mysql.Config{
        User:   os.Getenv("DBUSER"),
        Passwd: os.Getenv("DBPASS"),
        Net:    "tcp",
        Addr:   ip+":3306",
        DBName: "recordings",
    }
    // Get a database handle.
    var err error
    db, err = sql.Open("mysql", cfg.FormatDSN())
    if err != nil {
        log.Fatal(err)
    }

    pingErr := db.Ping()
    if pingErr != nil {
        log.Fatal(pingErr)
    }
    fmt.Println("Connected!")
	return db
}

// PerformTableQuery is used to perform a query on a table with a known structure.
// It returns a slice of RowData where each RowData represents a row in the table.
func PerformTableQuery[T any](query string) []con.RowData {
	db := Connect2DB("")
	var tableDef []T

	defer db.Close()

	rows, err := db.Query(query)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var e T

		s := reflect.ValueOf(&e).Elem()

		numCols := s.NumField()
		fmt.Println("numCols is", numCols)
		columns := make([]interface{}, numCols)
		for i := 0; i < numCols; i++ {
			field := s.Field(i)
			columns[i] = field.Addr().Interface()
		}

		if err := rows.Scan(columns...); err != nil {
			log.Fatal(err)
		}
		tableDef = append(tableDef, e)
	}

	var rd = []con.RowData{}

	for i := 0; i < len(tableDef); i++ {
		values := reflect.ValueOf(tableDef[i])

		r := con.RowData{
			Data: nil,
		}
		for ii := 0; ii < values.NumField(); ii++ {
			f := values.Field(ii)
			r.Data = append(r.Data, checkReflect(f))
		}
		rd = append(rd, r)
	}

	return rd
}

// This function is used to perform a generic query on the database without knowing the 
// structure of the table upfront. It returns a slice of maps where each map represents 
// a row in the table and the keys are the column names.
func PerformGenericQuery(query string) ([]map[string]interface{}, []interface{}) {

	db := Connect2DB("")
	defer db.Close()

	// Query the database
	rows, err := db.Query(query)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	// Get column names
	columns, err := rows.Columns()
	if err != nil {
		log.Fatal(err)
	}

	// Prepare a slice of interface{} to hold values for each column
	columnValues := make([]interface{}, len(columns))
	// Prepare a slice of pointers to hold references to each column value
	columnPointers := make([]interface{}, len(columns))
	for i := range columnValues {
		columnPointers[i] = &columnValues[i]
	}

	dataRows := []map[string]interface{}{}

	// Iterate through rows
	for rows.Next() {
		// Scan the row into the column pointers
		err := rows.Scan(columnPointers...)
		if err != nil {
			log.Fatal(err)
		}

		// Convert the column values into a map
		rowData := make(map[string]interface{})

		for i, colName := range columns {
			// Handle NULL values
			val := columnValues[i]
			if b, ok := val.([]byte); ok {
				rowData[colName] = string(b)			
			} else {
				rowData[colName] = val			
			}
		}		
		dataRows = append(dataRows, rowData)
	}

	// Check for errors during iteration
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	return dataRows, columnValues
}

func dbExec(query string) sql.Result {	
	db := Connect2DB("")
	defer db.Close()

	// Insert a row
	result, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}

	return result
}

func dbQuery(query string) *sql.Rows {
	db := Connect2DB("")
	defer db.Close()

	// Insert a row
	result, err := db.Query(query)
	if err != nil {
		log.Fatal(err)
	}

	return result
}

func checkReflect(f reflect.Value) string {
	if f.Kind().String() == "struct" {
		val := f.Interface().(sql.NullString)

		if val.Valid {
			fmt.Println("Valid Data:", val.String)
			return val.String
		} else {
			return "null"
		}
	}
	return f.String()
}