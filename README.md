# PostgreSQL Error Analysis Tool

A deep-dive tool for analyzing PostgreSQL error structures and protocol-level error handling. It systematically triggers and captures diverse error conditions to reveal how PostgreSQL communicates errors at both the application layer (via pgx) and the wire protocol level.

## What It Does

This tool generates a wide range of PostgreSQL errors and records their details to examine:

* **Error field structures** – Which fields appear in different error scenarios
* **Protocol-level behavior** – How errors are transmitted over the PostgreSQL wire protocol
* **Field mapping** – How pgx maps PostgreSQL protocol fields to its own structures
* **Error categorization** – Patterns of field usage across SQLSTATE codes

## Project Layout

```
├── main.go                     # Go program that generates 20+ error scenarios
├── go.mod                      # Go module definition (pgx/v5 dependency)
├── ERROR_FIELD_ANALYSIS.md     # Detailed breakdown of error field patterns
├── postgres_errors.pcap        # Network packet capture of PostgreSQL error traffic
├── data/                       # PostgreSQL database state from tests
└── logfile                     # PostgreSQL server logs
```

## Key Insights

1. **Core Fields** – Severity (S), Code (C), and Message (M) appear in all errors
2. **Context Fields** – Position (P), Detail (D), and Hint (H) are frequent in user-facing errors
3. **Debug Fields** – File (F), Line (L), and Routine (R) reference PostgreSQL source code
4. **Structured Fields** – Schema/Table/Column/Constraint names show up only when relevant
5. **Protocol Consistency** – Application-layer and wire protocol contain identical field data

## Error Types Covered

* **Syntax Errors** (42601) – SQL parsing issues
* **Object Not Found** (42P01, 42703, 42883) – Missing tables, columns, or functions
* **Constraint Violations** (23xxx) – Primary key, foreign key, check, not-null violations
* **Type Errors** (42846, 22xxx) – Invalid casts, numeric overflows
* **Runtime Errors** (57014, 22012) – Query cancellation, division by zero

## Running the Tool

### Requirements

* Go 1.24+
* PostgreSQL server (tested with 17.5)
* Optional: `tshark` for protocol captures

### Setup

1. Start PostgreSQL on port 5433 (or update the connection string in `main.go`)
2. Install dependencies:

   ```bash
   go mod download
   ```
3. Run the error generation tool:

   ```bash
   go run main.go
   ```

### Capturing Network Traffic (Optional)

```bash
# Start packet capture
sudo tshark -i lo0 -f "port 5433" -w postgres_errors.pcap

# In another terminal, run the tool
go run main.go

# Stop capture with Ctrl+C
```

## Who This Helps

* **Database Proxy Developers** – Knowing which error fields to preserve or filter
* **Error Handling Library Authors** – Mapping PostgreSQL error fields for robust parsing
* **Protocol Analysts** – Studying wire protocol structures in detail
* **Debugging Tool Builders** – Leveraging all available error context

## Analysis Output

`ERROR_FIELD_ANALYSIS.md` includes:

* Field-by-field documentation of PostgreSQL error structures
* Usage frequency by error category
* Wire protocol format breakdown
* Recommendations for proxy and driver implementations
* Complete test scenario coverage

## Technical Summary

* **Language** – Go with pgx/v5 driver
* **Protocol** – PostgreSQL wire protocol
* **Test Scope** – 20+ distinct error scenarios, major SQLSTATE categories
* **Capture Data** – Full packet capture for analysis

This project delivers an unmatched, side-by-side view of PostgreSQL error handling from both the application and network perspectives.
