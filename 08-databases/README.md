# Module 08: Databases

## Overview

Database interaction is fundamental to infrastructure tools. This module covers working with SQL databases, Redis, and etcd - the key-value store used by Kubernetes. You'll learn connection pooling, migrations, and best practices for data persistence.

**Why this matters for Infrastructure Engineering:**
- Infrastructure state needs persistent storage
- Kubernetes uses etcd as its backing store
- Configuration management often uses databases
- Metrics and logging systems require data storage

---

## Prerequisites

- Completed Part 1: Go Foundations
- Basic SQL knowledge
- Docker for running databases locally

---

## Learning Objectives

By the end of this module, you will be able to:

- [ ] Connect to PostgreSQL and perform CRUD operations
- [ ] Use connection pooling effectively
- [ ] Write and run database migrations
- [ ] Work with Redis for caching and queues
- [ ] Use etcd for configuration and coordination
- [ ] Handle transactions properly
- [ ] Test database code

---

## Key Concepts

### 1. PostgreSQL with database/sql

```go
import (
    "database/sql"
    "time"

    _ "github.com/lib/pq"
)

// Connection setup
func connectDB() (*sql.DB, error) {
    connStr := "host=localhost port=5432 user=postgres password=secret dbname=myapp sslmode=disable"

    db, err := sql.Open("postgres", connStr)
    if err != nil {
        return nil, err
    }

    // Configure connection pool
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(5)
    db.SetConnMaxLifetime(5 * time.Minute)

    // Verify connection
    if err := db.Ping(); err != nil {
        return nil, err
    }

    return db, nil
}

// Basic CRUD operations
type User struct {
    ID        int
    Name      string
    Email     string
    CreatedAt time.Time
}

// Create
func createUser(db *sql.DB, name, email string) (int, error) {
    var id int
    err := db.QueryRow(
        "INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id",
        name, email,
    ).Scan(&id)
    return id, err
}

// Read single
func getUser(db *sql.DB, id int) (*User, error) {
    user := &User{}
    err := db.QueryRow(
        "SELECT id, name, email, created_at FROM users WHERE id = $1",
        id,
    ).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)

    if err == sql.ErrNoRows {
        return nil, nil
    }
    return user, err
}

// Read multiple
func listUsers(db *sql.DB) ([]User, error) {
    rows, err := db.Query("SELECT id, name, email, created_at FROM users")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var users []User
    for rows.Next() {
        var u User
        if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt); err != nil {
            return nil, err
        }
        users = append(users, u)
    }

    return users, rows.Err()
}

// Update
func updateUser(db *sql.DB, id int, name, email string) error {
    result, err := db.Exec(
        "UPDATE users SET name = $1, email = $2 WHERE id = $3",
        name, email, id,
    )
    if err != nil {
        return err
    }

    affected, err := result.RowsAffected()
    if err != nil {
        return err
    }

    if affected == 0 {
        return sql.ErrNoRows
    }

    return nil
}

// Delete
func deleteUser(db *sql.DB, id int) error {
    _, err := db.Exec("DELETE FROM users WHERE id = $1", id)
    return err
}
```

### 2. Using sqlx (Enhanced database/sql)

```go
import (
    "github.com/jmoiron/sqlx"
    _ "github.com/lib/pq"
)

type User struct {
    ID        int       `db:"id"`
    Name      string    `db:"name"`
    Email     string    `db:"email"`
    CreatedAt time.Time `db:"created_at"`
}

func connectSqlx() (*sqlx.DB, error) {
    return sqlx.Connect("postgres", "postgres://user:pass@localhost/db")
}

// Get single record
func getUser(db *sqlx.DB, id int) (*User, error) {
    var user User
    err := db.Get(&user, "SELECT * FROM users WHERE id = $1", id)
    return &user, err
}

// Get multiple records
func listUsers(db *sqlx.DB) ([]User, error) {
    var users []User
    err := db.Select(&users, "SELECT * FROM users ORDER BY created_at DESC")
    return users, err
}

// Named queries
func createUser(db *sqlx.DB, user *User) error {
    query := `INSERT INTO users (name, email) VALUES (:name, :email) RETURNING id`
    rows, err := db.NamedQuery(query, user)
    if err != nil {
        return err
    }
    defer rows.Close()

    if rows.Next() {
        rows.Scan(&user.ID)
    }
    return nil
}

// In clause with named parameters
func getUsersByIDs(db *sqlx.DB, ids []int) ([]User, error) {
    query, args, err := sqlx.In("SELECT * FROM users WHERE id IN (?)", ids)
    if err != nil {
        return nil, err
    }

    query = db.Rebind(query)

    var users []User
    err = db.Select(&users, query, args...)
    return users, err
}
```

### 3. Transactions

```go
// Basic transaction
func transferFunds(db *sql.DB, fromID, toID int, amount float64) error {
    tx, err := db.Begin()
    if err != nil {
        return err
    }

    // Deferred rollback (no-op if committed)
    defer tx.Rollback()

    // Debit from account
    _, err = tx.Exec(
        "UPDATE accounts SET balance = balance - $1 WHERE id = $2",
        amount, fromID,
    )
    if err != nil {
        return err
    }

    // Credit to account
    _, err = tx.Exec(
        "UPDATE accounts SET balance = balance + $1 WHERE id = $2",
        amount, toID,
    )
    if err != nil {
        return err
    }

    return tx.Commit()
}

// Transaction wrapper
func withTransaction(db *sql.DB, fn func(*sql.Tx) error) error {
    tx, err := db.Begin()
    if err != nil {
        return err
    }

    defer func() {
        if p := recover(); p != nil {
            tx.Rollback()
            panic(p)
        }
    }()

    if err := fn(tx); err != nil {
        tx.Rollback()
        return err
    }

    return tx.Commit()
}

// Usage
err := withTransaction(db, func(tx *sql.Tx) error {
    // Multiple operations in transaction
    return nil
})
```

### 4. Migrations with golang-migrate

```bash
# Install migrate CLI
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Create migration
migrate create -ext sql -dir migrations -seq create_users_table
```

```sql
-- migrations/000001_create_users_table.up.sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- migrations/000001_create_users_table.down.sql
DROP TABLE IF EXISTS users;
```

```go
import (
    "github.com/golang-migrate/migrate/v4"
    "github.com/golang-migrate/migrate/v4/database/postgres"
    _ "github.com/golang-migrate/migrate/v4/source/file"
)

func runMigrations(db *sql.DB) error {
    driver, err := postgres.WithInstance(db, &postgres.Config{})
    if err != nil {
        return err
    }

    m, err := migrate.NewWithDatabaseInstance(
        "file://migrations",
        "postgres",
        driver,
    )
    if err != nil {
        return err
    }

    if err := m.Up(); err != nil && err != migrate.ErrNoChange {
        return err
    }

    return nil
}
```

### 5. Redis

```go
import (
    "context"
    "time"

    "github.com/redis/go-redis/v9"
)

func connectRedis() *redis.Client {
    return redis.NewClient(&redis.Options{
        Addr:     "localhost:6379",
        Password: "",
        DB:       0,
    })
}

func redisBasics(ctx context.Context, rdb *redis.Client) error {
    // Set with expiration
    err := rdb.Set(ctx, "key", "value", 10*time.Minute).Err()
    if err != nil {
        return err
    }

    // Get
    val, err := rdb.Get(ctx, "key").Result()
    if err == redis.Nil {
        fmt.Println("key does not exist")
    } else if err != nil {
        return err
    }
    fmt.Println("key:", val)

    // Delete
    rdb.Del(ctx, "key")

    return nil
}

// Caching pattern
func getWithCache(ctx context.Context, rdb *redis.Client, db *sql.DB, userID int) (*User, error) {
    cacheKey := fmt.Sprintf("user:%d", userID)

    // Try cache first
    cached, err := rdb.Get(ctx, cacheKey).Result()
    if err == nil {
        var user User
        json.Unmarshal([]byte(cached), &user)
        return &user, nil
    }

    // Cache miss - get from DB
    user, err := getUser(db, userID)
    if err != nil {
        return nil, err
    }

    // Store in cache
    data, _ := json.Marshal(user)
    rdb.Set(ctx, cacheKey, data, 5*time.Minute)

    return user, nil
}

// Pub/Sub
func redisPubSub(ctx context.Context, rdb *redis.Client) {
    // Publisher
    go func() {
        for i := 0; i < 10; i++ {
            rdb.Publish(ctx, "channel", fmt.Sprintf("message %d", i))
            time.Sleep(time.Second)
        }
    }()

    // Subscriber
    pubsub := rdb.Subscribe(ctx, "channel")
    defer pubsub.Close()

    for msg := range pubsub.Channel() {
        fmt.Println("Received:", msg.Payload)
    }
}

// Distributed lock
func redisLock(ctx context.Context, rdb *redis.Client, key string, ttl time.Duration) (bool, error) {
    return rdb.SetNX(ctx, key, "locked", ttl).Result()
}

func redisUnlock(ctx context.Context, rdb *redis.Client, key string) error {
    return rdb.Del(ctx, key).Err()
}
```

### 6. etcd

```go
import (
    "context"
    "time"

    clientv3 "go.etcd.io/etcd/client/v3"
)

func connectEtcd() (*clientv3.Client, error) {
    return clientv3.New(clientv3.Config{
        Endpoints:   []string{"localhost:2379"},
        DialTimeout: 5 * time.Second,
    })
}

func etcdBasics(ctx context.Context, client *clientv3.Client) error {
    // Put
    _, err := client.Put(ctx, "/config/database/host", "localhost")
    if err != nil {
        return err
    }

    // Get
    resp, err := client.Get(ctx, "/config/database/host")
    if err != nil {
        return err
    }

    for _, kv := range resp.Kvs {
        fmt.Printf("%s: %s\n", kv.Key, kv.Value)
    }

    // Get with prefix
    resp, err = client.Get(ctx, "/config/", clientv3.WithPrefix())
    if err != nil {
        return err
    }

    // Delete
    _, err = client.Delete(ctx, "/config/database/host")

    return err
}

// Watch for changes
func etcdWatch(ctx context.Context, client *clientv3.Client) {
    watchChan := client.Watch(ctx, "/config/", clientv3.WithPrefix())

    for watchResp := range watchChan {
        for _, event := range watchResp.Events {
            switch event.Type {
            case clientv3.EventTypePut:
                fmt.Printf("PUT: %s = %s\n", event.Kv.Key, event.Kv.Value)
            case clientv3.EventTypeDelete:
                fmt.Printf("DELETE: %s\n", event.Kv.Key)
            }
        }
    }
}

// Distributed lock with etcd
func etcdLock(ctx context.Context, client *clientv3.Client, lockKey string) error {
    session, err := concurrency.NewSession(client)
    if err != nil {
        return err
    }
    defer session.Close()

    mutex := concurrency.NewMutex(session, lockKey)

    if err := mutex.Lock(ctx); err != nil {
        return err
    }
    defer mutex.Unlock(ctx)

    // Critical section
    fmt.Println("Lock acquired, doing work...")

    return nil
}

// Leader election
func etcdLeaderElection(ctx context.Context, client *clientv3.Client) error {
    session, err := concurrency.NewSession(client)
    if err != nil {
        return err
    }
    defer session.Close()

    election := concurrency.NewElection(session, "/election/")

    // Campaign to become leader
    if err := election.Campaign(ctx, "node-1"); err != nil {
        return err
    }

    fmt.Println("I am the leader!")

    // Leader work...

    // Resign leadership
    return election.Resign(ctx)
}
```

### 7. Testing Database Code

```go
import (
    "testing"

    "github.com/DATA-DOG/go-sqlmock"
)

func TestGetUser(t *testing.T) {
    // Create mock database
    db, mock, err := sqlmock.New()
    if err != nil {
        t.Fatalf("error creating mock: %v", err)
    }
    defer db.Close()

    // Set up expectations
    rows := sqlmock.NewRows([]string{"id", "name", "email", "created_at"}).
        AddRow(1, "John", "john@example.com", time.Now())

    mock.ExpectQuery("SELECT .* FROM users").
        WithArgs(1).
        WillReturnRows(rows)

    // Call the function
    user, err := getUser(db, 1)
    if err != nil {
        t.Errorf("unexpected error: %v", err)
    }

    if user.Name != "John" {
        t.Errorf("expected name John, got %s", user.Name)
    }

    // Verify expectations were met
    if err := mock.ExpectationsWereMet(); err != nil {
        t.Errorf("unfulfilled expectations: %v", err)
    }
}

// Integration testing with testcontainers
import (
    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/wait"
)

func TestIntegration(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping integration test")
    }

    ctx := context.Background()

    // Start PostgreSQL container
    req := testcontainers.ContainerRequest{
        Image:        "postgres:15",
        ExposedPorts: []string{"5432/tcp"},
        Env: map[string]string{
            "POSTGRES_PASSWORD": "test",
            "POSTGRES_DB":       "testdb",
        },
        WaitingFor: wait.ForLog("database system is ready"),
    }

    container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
        ContainerRequest: req,
        Started:          true,
    })
    if err != nil {
        t.Fatal(err)
    }
    defer container.Terminate(ctx)

    // Get connection string
    host, _ := container.Host(ctx)
    port, _ := container.MappedPort(ctx, "5432")

    connStr := fmt.Sprintf("postgres://postgres:test@%s:%s/testdb?sslmode=disable", host, port.Port())

    // Run tests against real database
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        t.Fatal(err)
    }
    defer db.Close()

    // Your tests here...
}
```

---

## Hands-on Exercises

### Exercise 1: CRUD Application
Build a complete CRUD API for a blog:
1. Posts table with title, content, author
2. Comments table with foreign key
3. Pagination for listing
4. Full-text search

### Exercise 2: Connection Pool Tuning
Create a load test that:
1. Simulates many concurrent connections
2. Measures query performance
3. Tunes pool settings
4. Observes the effects

### Exercise 3: Caching Layer
Implement a caching layer:
1. Read-through cache
2. Write-through cache
3. Cache invalidation
4. TTL management

### Exercise 4: etcd Config Store
Build a configuration store with etcd:
1. Store app configuration
2. Watch for changes
3. Hot-reload on updates
4. Handle disconnections

### Exercise 5: Database Testing
Write comprehensive tests:
1. Unit tests with mocks
2. Integration tests with containers
3. Migration tests
4. Performance benchmarks

---

## Mini-Projects

### Project 1: Key-Value Store
Build a distributed key-value store.

**Requirements:**
- HTTP API for get/set/delete
- Multiple storage backends (memory, postgres, redis)
- TTL support
- Watch functionality
- Replication (bonus)

### Project 2: Job Queue
Create a job queue system.

**Requirements:**
- Enqueue/dequeue jobs
- Priority queues
- Delayed jobs
- Retry logic
- Dead letter queue

### Project 3: Configuration Service
Build a configuration management service.

**Requirements:**
- Store configurations by environment
- Version history
- Validation
- Change notifications
- Access control

### Project 4: Session Store
Create a session management system.

**Requirements:**
- Create/read/update/delete sessions
- Automatic expiration
- Redis backend
- Secure token generation
- Concurrent access

---

## Resources

### Official Documentation
- [database/sql Package](https://pkg.go.dev/database/sql)
- [pq (PostgreSQL driver)](https://github.com/lib/pq)
- [go-redis](https://github.com/redis/go-redis)
- [etcd Client](https://etcd.io/docs/v3.5/dev-guide/interacting_v3/)

### Libraries
- [sqlx](https://github.com/jmoiron/sqlx) - Extensions to database/sql
- [golang-migrate](https://github.com/golang-migrate/migrate) - Migrations
- [sqlmock](https://github.com/DATA-DOG/go-sqlmock) - SQL mocking
- [testcontainers-go](https://github.com/testcontainers/testcontainers-go) - Integration testing

### Tutorials
- [Go database/sql tutorial](http://go-database-sql.org/)
- [Working with PostgreSQL](https://www.calhoun.io/connecting-to-a-postgresql-database-with-gos-database-sql-package/)

---

## Checklist

### PostgreSQL
- [ ] Connect with proper config
- [ ] Configure connection pool
- [ ] CRUD operations
- [ ] Parameterized queries
- [ ] Handle NULL values
- [ ] Use transactions

### Migrations
- [ ] Create migrations
- [ ] Run up/down migrations
- [ ] Version control migrations
- [ ] Test migrations

### Redis
- [ ] Connect and configure
- [ ] Basic operations (get/set/delete)
- [ ] Expiration/TTL
- [ ] Pub/Sub
- [ ] Distributed locks

### etcd
- [ ] Connect to cluster
- [ ] Key-value operations
- [ ] Watch for changes
- [ ] Leader election
- [ ] Distributed locks

### Testing
- [ ] Mock database connections
- [ ] Integration tests with containers
- [ ] Test transactions
- [ ] Benchmark queries

---

## Next Steps

Congratulations on completing Part 2: Systems Programming! Move on to:

**[09-docker-containers](../09-docker-containers/)** - Working with containers and the Docker SDK.
