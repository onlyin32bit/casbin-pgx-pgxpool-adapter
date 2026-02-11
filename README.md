# Casbin pgx/pgxpool Adapter

[![Go Report Card](https://goreportcard.com/badge/github.com/onlyin32bit/casbin-pgx-pgxpool-adapter)](https://goreportcard.com/report/github.com/onlyin32bit/casbin-pgx-pgxpool-adapter)
[![Godoc](https://godoc.org/github.com/onlyin32bit/casbin-pgx-pgxpool-adapter?status.svg)](https://godoc.org/github.com/onlyin32bit/casbin-pgx-pgxpool-adapter)

Casbin adapter for PostgreSQL using [pgx](https://github.com/jackc/pgx) v5 and `pgxpool`.
This adapter is production-ready, supporting high-concurrency environments, custom configurations, contexts, and transactions.

## Features

- **High Performance**: Built on `pgx` v5 and `pgxpool`.
- **Production Ready**: Supports connection pooling, context (cancellation/timeouts), and transactions.
- **Flexible**: Configure table names and other settings via functional options.
- **Batch Operations**: Implements `BatchAdapter` for efficient bulk inserts/deletes.
- **Update Support**: Implements `UpdatableAdapter` (including `UpdateFilteredPolicies`).

## Installation

```bash
go get github.com/onlyin32bit/casbin-pgx-pgxpool-adapter
```

## Usage

### Basic Example

```go
package main

import (
	"log"

	"github.com/casbin/casbin/v3"
	pgxadapter "github.com/onlyin32bit/casbin-pgx-pgxpool-adapter"
)

func main() {
	// Initialize a Casbin adapter with default settings (table: "casbin_rule")
	// The connection string is standard PostgreSQL format.
	a, err := pgxadapter.NewAdapter("postgres://username:password@localhost:5432/database_name")
	if err != nil {
		log.Fatalf("error creating adapter: %v", err)
	}

	// Initialize the enforcer
	e, err := casbin.NewEnforcer("model.conf", a)
	if err != nil {
		log.Fatalf("error creating enforcer: %v", err)
	}

	// Load the policy from DB
	e.LoadPolicy()
	
	// Check permission
	ok, _ := e.Enforce("alice", "data1", "read")
	if ok {
		log.Println("permitted")
	}
}
```

### Advanced Configuration

You can configure the adapter using functional options.

#### Custom Table Name

```go
a, _ := pgxadapter.NewAdapter("postgres://...", 
    pgxadapter.WithTableName("my_custom_casbin_rule"),
)
```

#### Using an Existing pgxpool.Pool

Ideally, your application should share a single database pool.

```go
// Create your pool (singleton usually)
config, _ := pgxpool.ParseConfig("postgres://...")
pool, _ := pgxpool.NewWithConfig(context.Background(), config)

// Pass it to the adapter
a, err := pgxadapter.NewAdapterByDB(pool, pgxadapter.WithTableName("auth_rules"))
```

#### Using a Single Connection (pgx.Conn)

For scripts or low-concurrency tools where a pool is overkill.

```go
conn, _ := pgx.Connect(context.Background(), "postgres://...")
a, err := pgxadapter.NewAdapterByConn(conn)
```

### Transaction Support

The adapter fully supports transactions, allowing you to ensure atomic policy operations alongside your business logic.

```go
// 1. Start a transaction from the adapter
txCtx, err := a.BeginTransaction(context.Background())
if err != nil {
    // handle error
}

// 2. Perform operations using the transaction context
// Note: You must cast to the appropriate interface if using specific methods directly
// or just use it as an adapter for a temporary enforcer.

// Example: Direct modification
txAdapter := txCtx.(persist.BatchAdapter) 
err = txAdapter.AddPolicies("p", "p", [][]string{
    {"alice", "data1", "read"},
    {"bob", "data2", "write"},
})

if err != nil {
    txCtx.(persist.TransactionContext).Rollback()
    return
}

// 3. Commit
err = txCtx.(persist.TransactionContext).Commit()
```

### Context Support (Timeouts & Cancellation)

All internal database operations respect `context.Context`.

```go
// Create a context with a timeout
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()

// Use the *Ctx methods directly if needed, or pass the adapter to a library that supports it.
// Casbin core mostly uses the non-context methods, but you can call adapter methods directly:
err := a.LoadPolicyCtx(ctx, model)
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
