package db

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"strings"
	"unicode/utf8"

	_ "github.com/taosdata/driver-go/v3/taosWS"
)

var (
	cacheDSN string
	conn     *sql.DB
)

func Init(dsn string) {
	cacheDSN = dsn
}

func GetDB() (*sql.DB, error) {
	if conn != nil {
		return conn, nil
	}

	db, err := sql.Open("taosWS", cacheDSN)
	if err != nil {
		return nil, fmt.Errorf("failed to establish database connection: %v", err)
	}

	conn = db

	return conn, nil
}

func HandleQuery(query string, maxRows int) (string, error) {
	result, headers, err := DoQuery(query, maxRows)
	if err != nil {
		return "", err
	}

	s, err := MapToCSV(result, headers)
	if err != nil {
		return "", err
	}

	return s, nil
}

func DoQuery(query string, maxRows int) ([][]string, []string, error) {
	db, err := GetDB()
	if err != nil {
		return nil, nil, err
	}

	rows, err := db.Query(query)
	if err != nil {
		return nil, nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	cols, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}
	var result [][]string
	if maxRows > 0 {
		result = make([][]string, 0, maxRows)
	}
	for rows.Next() {
		if maxRows > 0 && len(result) >= maxRows {
			break
		}
		values := make([]interface{}, len(cols))
		for i := range values {
			values[i] = new(interface{})
		}

		err = rows.Scan(values...)

		if err != nil {
			return nil, nil, err
		}

		for i := range values {
			values[i] = *(values[i].(*interface{}))
		}

		resultRow := make([]string, len(cols))
		for i := range cols {
			switch v := values[i].(type) {
			case []byte:
				if utf8.Valid(v) {
					resultRow[i] = string(v)
				} else {
					resultRow[i] = fmt.Sprintf("%x", v)
				}
			default:
				resultRow[i] = fmt.Sprintf("%v", v)
			}
		}
		result = append(result, resultRow)
	}

	return result, cols, nil
}

func MapToCSV(result [][]string, headers []string) (string, error) {
	var builder strings.Builder
	writer := csv.NewWriter(&builder)

	err := writer.Write(headers)
	if err != nil {
		return "", fmt.Errorf("failed to write csv headers: %s", err)
	}
	err = writer.WriteAll(result)
	if err != nil {
		return "", fmt.Errorf("failed to write csv data: %s", err)
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return "", fmt.Errorf("failed to flush csv writer: %v", err)
	}

	return builder.String(), nil
}

func Cleanup() {
	if conn != nil {
		_ = conn.Close()
		conn = nil
	}
	cacheDSN = ""
}
