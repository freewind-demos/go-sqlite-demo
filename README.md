# Go SQLite Demo

## 简介

演示 Go 语言中使用 SQLite 数据库，包括增删改查和事务。

## 基本原理

使用 database/sql 接口操作数据库。go-sqlite3 是常用的驱动。

## 启动和使用

### 环境要求
- Go 1.21+

### 安装和运行

```bash
cd go-sqlite-demo
go mod tidy
go run main.go
```

## 教程

### 打开数据库

```go
import _ "github.com/mattn/go-sqlite3"

db, _ := sql.Open("sqlite3", "./test.db")
defer db.Close()
```

### 增删改

```go
// 插入
result, _ := db.Exec(`INSERT INTO users (name, age) VALUES (?, ?)`, "张三", 25)
id, _ := result.LastInsertId()

// 更新
db.Exec(`UPDATE users SET balance = ? WHERE id = ?`, 1000, 1)

// 删除
db.Exec(`DELETE FROM users WHERE id = ?`, 2)
```

### 查询

```go
// 单条
var name string
db.QueryRow("SELECT name FROM users WHERE id = ?", 1).Scan(&name)

// 多条
rows, _ := db.Query("SELECT * FROM users WHERE age > ?", 20)
defer rows.Close()
for rows.Next() {
    var u User
    rows.Scan(&u.ID, &u.Name, &u.Age)
}
```

### 事务

```go
tx, _ := db.Begin()
tx.Exec(...)
tx.Commit()
// 或 tx.Rollback()
```

### 要点

1. 使用 ? 避免 SQL 注入
2. defer rows.Close()
3. 检查 rows.Next()
4. 事务保证原子性
