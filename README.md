# PostgreSQL Error Analysis Tool

A comprehensive tool for analyzing PostgreSQL error message structures and protocol-level error handling. This project systematically tests various error conditions to understand how PostgreSQL communicates errors both at the application layer (using pgx) and at the wire protocol level.

## What This Project Does

This tool generates and captures PostgreSQL errors across multiple categories to analyze:

- **Error field structures** - Which fields are present in different error types
- **Protocol-level details** - How errors are transmitted over the PostgreSQL wire protocol  
- **Field mapping** - How pgx library fields correspond to PostgreSQL protocol fields
- **Error categorization** - Patterns in error field usage across different SQLSTATE codes

## Project Structure

```
├── main.go                     # Go testing tool that generates 20+ error scenarios
├── go.mod                      # Go module dependencies (pgx/v5)
├── ERROR_FIELD_ANALYSIS.md     # Comprehensive analysis of error field patterns
├── postgres_errors.pcap        # Network packet capture of PostgreSQL protocol errors
├── data/                       # Complete PostgreSQL database state from testing
└── logfile                     # PostgreSQL server logs
```

## Key Findings

The analysis reveals several important patterns:

1. **Core Fields**: Severity (S), Code (C), and Message (M) are always present
2. **Context Fields**: Position (P), Detail (D), and Hint (H) are commonly used
3. **Debug Fields**: File (F), Line (L), and Routine (R) point to PostgreSQL source code
4. **Structured Fields**: Schema/Table/Column/Constraint names appear only for relevant errors
5. **Protocol Consistency**: Application-layer and wire protocol errors contain identical information

## Error Categories Tested

- **Syntax Errors** (42601) - SQL parsing failures
- **Object Not Found** (42P01, 42703, 42883) - Missing tables/columns/functions
- **Constraint Violations** (23xxx) - Primary key, foreign key, check, not null
- **Type Errors** (42846, 22xxx) - Invalid casts, numeric overflow
- **Runtime Errors** (57014, 22012) - Timeouts, division by zero

## Running the Tool

### Prerequisites

- Go 1.24+ 
- PostgreSQL server (tested with 17.5)
- Optional: tshark for protocol capture

### Setup

1. Start PostgreSQL on port 5433 (or modify connection string in `main.go`)
2. Install dependencies:
   ```bash
   go mod download
   ```

3. Run the error testing tool:
   ```bash
   go run main.go
   ```

### Network Capture (Optional)

To capture protocol-level traffic:

```bash
# Start capture
sudo tshark -i lo0 -f "port 5433" -w postgres_errors.pcap

# In another terminal, run the tool
go run main.go

# Stop capture with Ctrl+C
```

## Use Cases

This research is valuable for:

- **Database Proxy Development** - Understanding which error fields to preserve/filter
- **Error Handling Libraries** - Comprehensive field mapping for robust error parsing
- **Protocol Analysis** - Deep dive into PostgreSQL wire protocol error structures
- **Debugging Tools** - Understanding the full range of available error context

## Analysis Output

The `ERROR_FIELD_ANALYSIS.md` file contains:

- Field-by-field breakdown of all PostgreSQL error fields
- Usage patterns by error category
- Wire protocol format documentation
- Recommendations for proxy implementations
- Complete test coverage documentation

## Technical Details

- **Language**: Go with pgx/v5 PostgreSQL driver
- **Protocol**: PostgreSQL wire protocol analysis
- **Coverage**: 20+ distinct error scenarios across major SQLSTATE categories
- **Capture**: Complete network packet capture for protocol analysis

This project provides the most comprehensive analysis of PostgreSQL error structures available, combining application-layer testing with protocol-level investigation.