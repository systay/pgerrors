# PostgreSQL Error Field Analysis

This document analyzes PostgreSQL error messages captured from both the application layer (pgx) and the network protocol layer (tcpdump/tshark).

## Environment Setup

- PostgreSQL 17.5 running on port 5433
- Go client using pgx/v5 library
- Network traffic captured with tshark
- 20+ different error scenarios tested

## Error Field Mappings

Based on our testing, here are the PostgreSQL error fields and their usage patterns:

### Always Present Fields

| Field | pgx Field | Description | Example |
|-------|-----------|-------------|---------|
| S (Severity) | `Severity` | ERROR, FATAL, PANIC, WARNING, NOTICE, DEBUG, INFO, LOG | "ERROR" |
| C (Code) | `Code` | 5-character SQLSTATE error code | "42601", "23505" |
| M (Message) | `Message` | Primary human-readable error message | "syntax error at or near \"SELCT\"" |

### Commonly Present Fields

| Field | pgx Field | Description | Usage Examples |
|-------|-----------|-------------|----------------|
| D (Detail) | `Detail` | Additional error detail | "Key (id)=(1) already exists." |
| H (Hint) | `Hint` | Suggestion for fixing the error | "No function matches the given name and argument types..." |
| P (Position) | `Position` | Character position in query string | "1", "15", "8" |
| F (File) | `File` | Source file where error occurred | "scan.l", "parse_relation.c" |
| L (Line) | `Line` | Line number in source file | "1248", "1452" |
| R (Routine) | `Routine` | Function name where error occurred | "scanner_yyerror", "parserOpenTable" |

### Context-Specific Fields

| Field | pgx Field | Description | When Used |
|-------|-----------|-------------|-----------|
| W (Where) | `Where` | Error context location | Complex queries, triggers, functions |
| s (Schema) | `SchemaName` | Schema name | Schema-related errors |
| t (Table) | `TableName` | Table name | Table-related constraint violations |
| c (Column) | `ColumnName` | Column name | Column-related errors |
| d (Data Type) | `DataTypeName` | Data type name | Type conversion errors |
| n (Constraint) | `ConstraintName` | Constraint name | Constraint violations |
| q (Internal Query) | `InternalQuery` | Internal query text | Complex operations |
| p (Internal Position) | `InternalPosition` | Position in internal query | Complex operations |

## Error Categories and Field Usage

### 1. Syntax Errors (42601)
**Example**: `SELCT * FROM table`
- **Always**: S, C, M, P, F, L, R
- **Never**: D, H, W, schema/table/column info

### 2. Object Not Found (42P01, 42703, 42883)
**Examples**: Missing table, column, function
- **Always**: S, C, M, P, F, L, R
- **Sometimes**: H (for function signature suggestions)
- **Never**: D, W, constraint info

### 3. Constraint Violations (23xxx)
**Examples**: Primary key, foreign key, check, not null
- **Always**: S, C, M, F, L, R
- **Usually**: D (failing row/key info)
- **Sometimes**: t, n (table/constraint names)
- **For FK**: s (schema), references to parent table

### 4. Type Errors (42846, 22xxx)
**Examples**: Invalid casts, numeric overflow
- **Always**: S, C, M, F, L, R
- **Sometimes**: P (position), D (detailed explanation)
- **For numeric**: Precision/scale details in D

### 5. Runtime Errors (57014, 22012)
**Examples**: Timeouts, division by zero
- **Always**: S, C, M, F, L, R
- **Usually**: No additional context fields
- **Timeout errors**: May include query text context

## Protocol Analysis

The network capture shows PostgreSQL protocol messages containing error information in wire format. The error response message type 'E' contains field-value pairs where each field is identified by a single character code.

### Wire Format Structure
```
Message Type: 'E' (Error Response)
Message Length: [4 bytes]
Field Code: [1 byte] (S, C, M, D, H, P, etc.)
Field Value: [null-terminated string]
... (repeat for each field)
Terminal: [null byte]
```

## Key Findings

1. **Severity and Code are always present** - These are the minimum required fields
2. **Message is always human-readable** - Primary error description
3. **Position is common but not universal** - Only when query parsing is involved  
4. **Detail provides structured info** - Machine-parseable details about the error
5. **File/Line/Routine are debugging aids** - Point to PostgreSQL source code
6. **Context fields are sparse** - Schema/Table/Column only for relevant errors
7. **Hint is advisory** - Suggestions for error resolution

## Testing Coverage

Our testing covered these SQLSTATE categories:
- **42xxx**: Syntax/semantic errors (42601, 42P01, 42703, 42846, 42883)
- **23xxx**: Integrity constraint violations (23502, 23503, 23505, 23514)  
- **22xxx**: Data exception (22003, 22012, 22021, 2201B)
- **57xxx**: Operator intervention (57014)

## Recommendations for Proxy Implementation

1. **Always preserve S, C, M fields** - Core error information
2. **Forward D and H when present** - Critical for debugging
3. **Consider filtering F, L, R** - May expose internal PostgreSQL details
4. **Preserve P for query errors** - Essential for client-side error highlighting
5. **Forward constraint info (t, n, c)** - Important for application error handling
6. **Handle W field carefully** - May contain sensitive context information

## Network Packet Analysis

The captured traffic shows the PostgreSQL wire protocol in action. Each error generates:
1. Query message from client
2. Error response from server with field-value pairs
3. Ready for query message to return to idle state

The raw packet capture is available in `postgres_errors.pcap` for detailed protocol analysis.