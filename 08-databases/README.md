# Module 08: Databases 💾

> **The pitch:** Three databases, three personalities: Postgres (the reliable workhorse), Redis (the speed demon), and etcd (the brain of Kubernetes — literally, your whole cluster lives inside it). By the end you'll have built a URL shortener with a cache layer, which is a real interview-question-grade project.

**⏱️ Total: ~6–7 hours in 20–30 min quests.**

**You need:** Modules 01–03 + Docker installed (just to *run* the databases — one command each, no Docker knowledge needed yet; that's Module 09).

---

## 🚀 Quick Win (7 minutes — talk to a real database)

```bash
# 1. A real Postgres in one line (delete it later with: docker rm -f pg)
docker run -d --name pg -e POSTGRES_PASSWORD=secret -p 5432:5432 postgres:16

mkdir -p ~/go-quests/08 && cd ~/go-quests/08
go mod init quests/08
go get github.com/lib/pq
cat << 'EOF' > main.go
package main

import (
    "database/sql"
    "fmt"
    "log"

    _ "github.com/lib/pq"
)

func main() {
    db, err := sql.Open("postgres",
        "host=localhost user=postgres password=secret sslmode=disable")
    if err != nil {
        log.Fatal(err)
    }
    var version string
    if err := db.QueryRow("SELECT version()").Scan(&version); err != nil {
        log.Fatal(err)
    }
    fmt.Println("🐘 says:", version)
}
EOF
go run main.go
```

Your Go code just had a conversation with PostgreSQL. ✅ That `_ "github.com/lib/pq"` blank import from Module 01? This is what it was for — the driver registers itself.

> 🔁 **Back after a break?** `docker start pg`, run the Quick Win, next unticked box.

---

## 🗺️ Quest Map

| Quest | Time | You get |
|-------|------|---------|
| 1. Postgres CRUD 🌟 | ~30 min | The Query/Scan rhythm you'll use forever |
| 2. Transactions | ~20 min | All-or-nothing operations |
| 3. Migrations | ~20 min | Schema changes as versioned files |
| 4. Redis | ~25 min | Caching — the classic pattern |
| 5. etcd | ~25 min | Meet Kubernetes' actual brain |
| 6. Testing DB code | ~20 min | sqlmock — Module 04's fakes, database edition |
| 🏗️ Boss fight | ~90 min | URL shortener: Postgres + Redis cache |

---

## Quest 1: Postgres CRUD 🌟 ⏱️ ~30 min

**One sentence:** Everything is Query → Scan-into-variables → check `sql.ErrNoRows`, with `$1 $2` placeholders keeping you safe from SQL injection.

```go
// Create — RETURNING gives back the generated id:
var id int
err := db.QueryRow(
    "INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id",
    name, email,
).Scan(&id)

// Read one:
u := &User{}
err = db.QueryRow("SELECT id, name, email FROM users WHERE id = $1", id).
    Scan(&u.ID, &u.Name, &u.Email)
if err == sql.ErrNoRows {
    // not found — a normal outcome, not a disaster
}

// Read many — the rows loop, a rhythm worth internalizing:
rows, err := db.Query("SELECT id, name, email FROM users")
if err != nil { return nil, err }
defer rows.Close()
for rows.Next() {
    var u User
    if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
        return nil, err
    }
    users = append(users, u)
}
return users, rows.Err()

// Update/Delete:
_, err = db.Exec("DELETE FROM users WHERE id = $1", id)
```

⚠️ **The rule that keeps you off the news:** never build SQL with `fmt.Sprintf`. Always `$1, $2` placeholders. Always.

**👐 Try it now:** Create the table straight from Go (`db.Exec` a `CREATE TABLE IF NOT EXISTS users (...)`), then write and call all four CRUD functions. Watch rows survive program restarts — that's the whole point of databases, and it never stops being a little bit magic.

**🎯 Done when:** you insert 2 users, restart the program, and they're still there.

- [ ] Quest 1 complete 🌟

---

## Quest 2: Transactions ⏱️ ~20 min

**One sentence:** `Begin` → do several things → `Commit`, and if anything fails the deferred `Rollback` makes it all never-have-happened.

```go
func transferFunds(db *sql.DB, fromID, toID int, amount float64) error {
    tx, err := db.Begin()
    if err != nil { return err }
    defer tx.Rollback() // harmless no-op if we commit; lifesaver if we bail early

    if _, err := tx.Exec("UPDATE accounts SET balance = balance - $1 WHERE id = $2", amount, fromID); err != nil {
        return err
    }
    if _, err := tx.Exec("UPDATE accounts SET balance = balance + $1 WHERE id = $2", amount, toID); err != nil {
        return err
    }
    return tx.Commit()
}
```

**👐 Try it now:** Build the accounts table, seed two accounts, transfer money. Then make the second UPDATE fail on purpose (typo the table name) and confirm the first update *didn't* happen. Money neither created nor destroyed — banking regulators love this one trick.

**🎯 Done when:** a mid-transaction failure leaves balances untouched.

- [ ] Quest 2 complete

---

## Quest 3: Migrations ⏱️ ~20 min

**One sentence:** Schema changes live in numbered `.up.sql`/`.down.sql` files, so every environment can replay them in order — it's git-for-your-schema.

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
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

```bash
migrate -path migrations -database "postgres://postgres:secret@localhost:5432/postgres?sslmode=disable" up
```

**👐 Try it now:** Move your Quest 1 `CREATE TABLE` into a migration, run `up`, then `down`, then `up` again. Add a second migration that adds a column. Time-travel achieved.

**🎯 Done when:** `up`/`down`/`up` round-trips cleanly and you never hand-type `CREATE TABLE` in psql again.

- [ ] Quest 3 complete

---

## Quest 4: Redis ⏱️ ~25 min

**One sentence:** Redis is a dictionary on the network with superpowers (TTLs, pub/sub, atomic ops) — and the cache-aside pattern here is 80% of what it's used for in the wild.

```bash
docker run -d --name redis -p 6379:6379 redis:7
go get github.com/redis/go-redis/v9
```

```go
rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

// It's a dictionary with an expiry date:
rdb.Set(ctx, "greeting", "hello", 10*time.Minute)
val, err := rdb.Get(ctx, "greeting").Result()
if err == redis.Nil { /* key expired or never existed */ }

// THE caching pattern (cache-aside) — memorize the shape:
func getUserCached(ctx context.Context, rdb *redis.Client, db *sql.DB, id int) (*User, error) {
    key := fmt.Sprintf("user:%d", id)

    if cached, err := rdb.Get(ctx, key).Result(); err == nil {
        var u User
        json.Unmarshal([]byte(cached), &u)
        return &u, nil                     // 🏎️ cache hit: microseconds
    }

    u, err := getUser(db, id)              // 🐢 cache miss: hit Postgres
    if err != nil { return nil, err }

    data, _ := json.Marshal(u)
    rdb.Set(ctx, key, data, 5*time.Minute) // stash for next time
    return u, nil
}
```

**👐 Try it now:** Wire this in front of your Quest 1 `getUser` with hit/miss print statements. Call it twice — watch `MISS` then `HIT`. Add timing and see the speed gap.

**🎯 Done when:** second call prints `HIT` and is visibly faster.

- [ ] Quest 4 complete

---

## Quest 5: etcd — Kubernetes' Brain 🧠 ⏱️ ~25 min

**One sentence:** etcd is a key-value store whose party trick is **watch** — you subscribe to a key prefix and get pushed every change, which is *literally the mechanism* that makes Kubernetes reactive.

```bash
docker run -d --name etcd -p 2379:2379 quay.io/coreos/etcd:v3.5.9 \
  etcd --advertise-client-urls http://0.0.0.0:2379 --listen-client-urls http://0.0.0.0:2379
go get go.etcd.io/etcd/client/v3
```

```go
client, err := clientv3.New(clientv3.Config{
    Endpoints: []string{"localhost:2379"}, DialTimeout: 5 * time.Second,
})

client.Put(ctx, "/config/app/loglevel", "debug")
resp, _ := client.Get(ctx, "/config/", clientv3.WithPrefix())

// The magic — a channel of changes:
watchChan := client.Watch(ctx, "/config/", clientv3.WithPrefix())
for watchResp := range watchChan {
    for _, ev := range watchResp.Events {
        fmt.Printf("🔔 %s: %s = %s\n", ev.Type, ev.Kv.Key, ev.Kv.Value)
    }
}
```

**👐 Try it now:** Terminal A runs the watcher. Terminal B runs a program that Puts new values. Watch A light up in real time. Now hold this thought: *when you `kubectl apply` something, this exact push is how every controller finds out.* You've seen behind the curtain two modules early.

**🎯 Done when:** terminal A reacts instantly to writes from terminal B.

- [ ] Quest 5 complete

---

## Quest 6: Testing DB Code ⏱️ ~20 min

**One sentence:** [sqlmock](https://github.com/DATA-DOG/go-sqlmock) hands you a fake `*sql.DB` that returns scripted rows — Module 04 fakes, database edition, zero Postgres required.

```go
func TestGetUser(t *testing.T) {
    db, mock, _ := sqlmock.New()
    defer db.Close()

    rows := sqlmock.NewRows([]string{"id", "name", "email"}).
        AddRow(1, "Ada", "ada@example.com")
    mock.ExpectQuery("SELECT .* FROM users").WithArgs(1).WillReturnRows(rows)

    user, err := getUser(db, 1)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if user.Name != "Ada" {
        t.Errorf("got %s; want Ada", user.Name)
    }
}
```

(For later, when it matters: [testcontainers-go](https://github.com/testcontainers/testcontainers-go) spins up *real* throwaway Postgres containers inside tests. File it away.)

**🎯 Done when:** your `getUser` test passes with `docker stop pg` — no database running at all.

- [ ] Quest 6 complete

---

## 🏗️ Boss Fight: URL Shortener ⏱️ ~90 min (3 tidy sessions)

The classic system-design interview project — and you already know every ingredient: HTTP (Module 06), Postgres (Quest 1), Redis caching (Quest 4).

**The spec:**
1. `POST /shorten` with `{"url": "https://very-long-url..."}` → returns `{"code": "a1B2c3"}` (random 6 chars); store code→URL in Postgres (via a migration! Quest 3)
2. `GET /{code}` → HTTP 302 redirect to the stored URL
3. Redis cache on lookups: hit Redis first, fall back to Postgres, populate cache (Quest 4 pattern verbatim)
4. `GET /stats/{code}` → click count (increment in Redis with `Incr` — atomic, no mutex needed)
5. Unknown code → clean 404 JSON, not a panic

**Session split:** ① shorten + store + redirect (Postgres only), ② Redis cache layer, ③ stats + polish.

**🎯 Done when:** you shorten a real URL, open `localhost:8080/a1B2c3` in your browser, and land on the real page. Then show someone. Seriously — this one demos well.

- [ ] 🏆 Boss down — **commit:** `git commit -am "Module 08: URL shortener with cache — hire me 💾"`

---

## 🧪 Optional Side Quests

- **Job queue** (~45 min): Redis `LPUSH`/`BRPOP` = a real work queue. Producer + 3 worker goroutines (Module 03 reunion tour).
- **Config hot-reload** (~30 min): app reads config from etcd and updates itself live via watch. This is 60% of a Kubernetes controller already.
- **sqlx upgrade** (~20 min): swap Quest 1's manual `Scan` chains for [sqlx](https://github.com/jmoiron/sqlx)'s `db.Get(&user, ...)` with struct tags. Feel the boilerplate melt.

---

## 😵 Overwhelmed? The minimum viable module

Quest 1 + Quest 4 + boss fight without the stats endpoint. Postgres CRUD and cache-aside are the two skills everything else assumes. etcd can wait until Module 10 makes it exciting.

---

## 📚 If you want more

- [Go database/sql tutorial](http://go-database-sql.org/) — short and definitive
- [go-redis docs](https://github.com/redis/go-redis) · [etcd docs](https://etcd.io/docs/)
- [golang-migrate](https://github.com/golang-migrate/migrate)

---

## ➡️ Next up

🎉 **Part 2 complete — you're a systems programmer now.** The container saga begins:

**[09-docker-containers](../09-docker-containers/)** — you'll control Docker *from Go code*, which is exactly as cool as it sounds.
