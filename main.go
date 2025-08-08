package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ErrorTest struct {
	Name        string
	Description string
	Query       string
	Setup       []string
}

func main() {
	ctx := context.Background()
	
	connString := "postgres://systay@localhost:5433/postgres?sslmode=disable"
	
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		log.Fatalf("Failed to parse config: %v", err)
	}
	
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		log.Fatalf("Failed to create pool: %v", err)
	}
	defer pool.Close()
	
	fmt.Println("PostgreSQL Error Testing Tool")
	fmt.Println("============================")
	
	tests := []ErrorTest{
		{
			Name:        "Syntax Error",
			Description: "Basic SQL syntax error",
			Query:       "SELCT * FROM nonexistent_table",
		},
		{
			Name:        "Table Does Not Exist",
			Description: "Reference to non-existent table",
			Query:       "SELECT * FROM nonexistent_table",
		},
		{
			Name:        "Column Does Not Exist", 
			Description: "Reference to non-existent column",
			Setup:       []string{"CREATE TEMP TABLE test_table (id INTEGER)"},
			Query:       "SELECT nonexistent_column FROM test_table",
		},
		{
			Name:        "Type Mismatch",
			Description: "Data type conversion error",
			Setup:       []string{"CREATE TEMP TABLE test_table (id INTEGER)"},
			Query:       "SELECT id::DATE FROM test_table",
		},
		{
			Name:        "Divide by Zero",
			Description: "Division by zero error",
			Query:       "SELECT 1/0",
		},
		{
			Name:        "Primary Key Violation",
			Description: "Duplicate key value violates unique constraint",
			Setup: []string{
				"CREATE TEMP TABLE test_pk (id INTEGER PRIMARY KEY)",
				"INSERT INTO test_pk (id) VALUES (1)",
			},
			Query: "INSERT INTO test_pk (id) VALUES (1)",
		},
		{
			Name:        "Foreign Key Violation",
			Description: "Insert/update violates foreign key constraint",
			Setup: []string{
				"CREATE TEMP TABLE parent_table (id INTEGER PRIMARY KEY)",
				"CREATE TEMP TABLE child_table (id INTEGER, parent_id INTEGER REFERENCES parent_table(id))",
			},
			Query: "INSERT INTO child_table (id, parent_id) VALUES (1, 999)",
		},
		{
			Name:        "Check Constraint Violation",
			Description: "New row violates check constraint",
			Setup: []string{
				"CREATE TEMP TABLE test_check (id INTEGER CHECK (id > 0))",
			},
			Query: "INSERT INTO test_check (id) VALUES (-1)",
		},
		{
			Name:        "Not Null Violation",
			Description: "NULL value in column violates not-null constraint",
			Setup: []string{
				"CREATE TEMP TABLE test_notnull (id INTEGER NOT NULL)",
			},
			Query: "INSERT INTO test_notnull (id) VALUES (NULL)",
		},
		{
			Name:        "Invalid Regular Expression",
			Description: "Invalid regular expression",
			Query:       "SELECT 'test' ~ '[invalid'",
		},
		{
			Name:        "Numeric Overflow",
			Description: "Numeric field overflow",
			Query:       "SELECT 99999999999999999999999999999999999999999999999999999999999999999999999999::NUMERIC(5,2)",
		},
		{
			Name:        "Connection Limit Exceeded",
			Description: "Too many connections (simulated)",
			Query:       "SELECT pg_sleep(0.1)",
		},
		{
			Name:        "Lock Timeout",
			Description: "Lock wait timeout (we'll set a very short timeout)",
			Setup: []string{
				"SET lock_timeout = '1ms'",
				"CREATE TEMP TABLE test_lock (id INTEGER)",
			},
			Query: "SELECT * FROM test_lock FOR UPDATE",
		},
		{
			Name:        "Statement Timeout", 
			Description: "Query execution timeout",
			Setup: []string{
				"SET statement_timeout = '100ms'",
			},
			Query: "SELECT pg_sleep(1)",
		},
		{
			Name:        "Invalid Function",
			Description: "Function does not exist",
			Query:       "SELECT nonexistent_function()",
		},
		{
			Name:        "Array Index Out of Bounds",
			Description: "Array subscript out of bounds",
			Query:       "SELECT ARRAY[1,2,3][10]",
		},
		{
			Name:        "Invalid UTF-8 Sequence",
			Description: "Invalid byte sequence for encoding UTF8",
			Query:       "SELECT E'\\x80'::TEXT",
		},
		{
			Name:        "Insufficient Privilege",
			Description: "Permission denied for operation",
			Query:       "CREATE USER test_user",
		},
		{
			Name:        "Deadlock Detected", 
			Description: "Deadlock detected (hard to simulate reliably)",
			Query:       "SELECT 1",
		},
		{
			Name:        "Query Cancelled",
			Description: "Query was cancelled",
			Query:       "SELECT pg_cancel_backend(pg_backend_pid())",
		},
	}
	
	for _, test := range tests {
		fmt.Printf("\n--- %s ---\n", test.Name)
		fmt.Printf("Description: %s\n", test.Description)
		
		conn, err := pool.Acquire(ctx)
		if err != nil {
			log.Printf("Failed to acquire connection: %v", err)
			continue
		}
		
		// Run setup queries
		for _, setupQuery := range test.Setup {
			_, err := conn.Exec(ctx, setupQuery)
			if err != nil {
				log.Printf("Setup failed: %v", err)
				break
			}
		}
		
		// Execute the error-triggering query
		fmt.Printf("Query: %s\n", test.Query)
		
		// Create a context with timeout for some tests
		testCtx := ctx
		if test.Name == "Statement Timeout" {
			var cancel context.CancelFunc
			testCtx, cancel = context.WithTimeout(ctx, 2*time.Second)
			defer cancel()
		}
		
		// Execute and capture error
		rows, err := conn.Query(testCtx, test.Query)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			
			// Try to extract pgx error details
			if pgxErr, ok := err.(*pgconn.PgError); ok {
				fmt.Printf("  Severity: %s\n", pgxErr.Severity)
				fmt.Printf("  Code: %s\n", pgxErr.Code)
				fmt.Printf("  Message: %s\n", pgxErr.Message)
				if pgxErr.Detail != "" {
					fmt.Printf("  Detail: %s\n", pgxErr.Detail)
				}
				if pgxErr.Hint != "" {
					fmt.Printf("  Hint: %s\n", pgxErr.Hint)
				}
				if pgxErr.Position != 0 {
					fmt.Printf("  Position: %d\n", pgxErr.Position)
				}
				if pgxErr.InternalPosition != 0 {
					fmt.Printf("  Internal Position: %d\n", pgxErr.InternalPosition)
				}
				if pgxErr.InternalQuery != "" {
					fmt.Printf("  Internal Query: %s\n", pgxErr.InternalQuery)
				}
				if pgxErr.Where != "" {
					fmt.Printf("  Where: %s\n", pgxErr.Where)
				}
				if pgxErr.SchemaName != "" {
					fmt.Printf("  Schema: %s\n", pgxErr.SchemaName)
				}
				if pgxErr.TableName != "" {
					fmt.Printf("  Table: %s\n", pgxErr.TableName)
				}
				if pgxErr.ColumnName != "" {
					fmt.Printf("  Column: %s\n", pgxErr.ColumnName)
				}
				if pgxErr.DataTypeName != "" {
					fmt.Printf("  Data Type: %s\n", pgxErr.DataTypeName)
				}
				if pgxErr.ConstraintName != "" {
					fmt.Printf("  Constraint: %s\n", pgxErr.ConstraintName)
				}
				if pgxErr.File != "" {
					fmt.Printf("  File: %s\n", pgxErr.File)
				}
				if pgxErr.Line != 0 {
					fmt.Printf("  Line: %d\n", pgxErr.Line)
				}
				if pgxErr.Routine != "" {
					fmt.Printf("  Routine: %s\n", pgxErr.Routine)
				}
			}
		} else {
			// No error occurred, try to read results
			defer rows.Close()
			for rows.Next() {
				// Just consume the rows
			}
			if err := rows.Err(); err != nil {
				fmt.Printf("Row iteration error: %v\n", err)
			} else {
				fmt.Println("Query executed successfully (no error)")
			}
		}
		
		conn.Release()
		
		// Small delay between tests
		time.Sleep(100 * time.Millisecond)
	}
	
	fmt.Println("\nError testing complete!")
}