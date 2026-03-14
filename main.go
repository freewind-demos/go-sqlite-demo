package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

// User 表对应的结构体
type User struct {
	ID       int64
	Name     string
	Email    string
	Age      int
	Balance  float64
	Created  string
}

func main() {
	// ========== 创建数据库 ==========
	fmt.Println("=== 创建数据库 ===")

	// 删除已存在的数据库文件
	os.Remove("test.db")

	// 打开数据库（需要导入 _ "github.com/mattn/go-sqlite3"）
	db, err := sql.Open("sqlite3", "./test.db")
	if err != nil {
		log.Fatalf("打开数据库失败: %v\n", err)
	}
	defer db.Close()

	// ========== 创建表 ==========
	fmt.Println("=== 创建表 ===")

	// 创建用户表
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT UNIQUE,
		age INTEGER,
		balance REAL DEFAULT 0,
		created DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err = db.Exec(schema)
	if err != nil {
		log.Fatalf("创建表失败: %v\n", err)
	}
	fmt.Println("表创建成功")

	// ========== 插入数据 ==========
	fmt.Println("\n=== 插入数据 ===")

	// 单条插入
	result, err := db.Exec(`
		INSERT INTO users (name, email, age, balance)
		VALUES (?, ?, ?, ?)
	`, "张三", "zhangsan@example.com", 25, 1000.50)
	if err != nil {
		log.Fatalf("插入失败: %v\n", err)
	}

	// 获取插入的ID
	id, _ := result.LastInsertId()
	fmt.Printf("插入用户 ID: %d\n", id)

	// 批量插入
	users := []struct {
		name   string
		email  string
		age    int
		balance float64
	}{
		{"李四", "lisi@example.com", 30, 2000.00},
		{"王五", "wangwu@example.com", 28, 1500.75},
		{"赵六", "zhaoliu@example.com", 35, 3000.00},
	}

	for _, u := range users {
		_, err := db.Exec(`
			INSERT INTO users (name, email, age, balance)
			VALUES (?, ?, ?, ?)
		`, u.name, u.email, u.age, u.balance)
		if err != nil {
			log.Printf("插入 %s 失败: %v\n", u.name, err)
		}
	}
	fmt.Println("批量插入完成")

	// ========== 查询数据 ==========
	fmt.Println("\n=== 查询数据 ===")

	// 查询单条
	var user User
	err = db.QueryRow("SELECT id, name, email, age, balance FROM users WHERE id = ?", 1).
		Scan(&user.ID, &user.Name, &user.Email, &user.Age, &user.Balance)
	if err != nil {
		log.Fatalf("查询失败: %v\n", err)
	}
	fmt.Printf("用户1: ID=%d, Name=%s, Email=%s, Age=%d, Balance=%.2f\n",
		user.ID, user.Name, user.Email, user.Age, user.Balance)

	// 查询多条
	rows, err := db.Query("SELECT id, name, email, age, balance FROM users WHERE age > ?", 20)
	if err != nil {
		log.Fatalf("查询失败: %v\n", err)
	}
	defer rows.Close()

	fmt.Println("\n年龄大于20的用户:")
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Name, &u.Email, &u.Age, &u.Balance)
		fmt.Printf("  - ID=%d, Name=%s, Age=%d\n", u.ID, u.Name, u.Age)
	}

	// ========== 更新数据 ==========
	fmt.Println("\n=== 更新数据 ===")

	// 更新余额
	_, err = db.Exec("UPDATE users SET balance = balance + ? WHERE id = ?", 500.00, 1)
	if err != nil {
		log.Fatalf("更新失败: %v\n", err)
	}
	fmt.Println("更新余额成功")

	// 验证更新结果
	var newBalance float64
	db.QueryRow("SELECT balance FROM users WHERE id = ?", 1).Scan(&newBalance)
	fmt.Printf("用户1新余额: %.2f\n", newBalance)

	// ========== 删除数据 ==========
	fmt.Println("\n=== 删除数据 ===")

	// 删除用户
	_, err = db.Exec("DELETE FROM users WHERE id = ?", 2)
	if err != nil {
		log.Fatalf("删除失败: %v\n", err)
	}
	fmt.Println("删除用户成功")

	// ========== 事务 ==========
	fmt.Println("\n=== 事务 ===")

	tx, err := db.Begin()
	if err != nil {
		log.Fatalf("开始事务失败: %v\n", err)
	}

	// 批量操作
	_, err = tx.Exec("INSERT INTO users (name, email, age, balance) VALUES (?, ?, ?, ?)",
		"事务用户", "transaction@example.com", 40, 5000)
	if err != nil {
		tx.Rollback()
		log.Fatalf("事务插入失败: %v\n", err)
	}

	// 提交事务
	err = tx.Commit()
	if err != nil {
		log.Fatalf("提交事务失败: %v\n", err)
	}
	fmt.Println("事务提交成功")

	// ========== 统计查询 ==========
	fmt.Println("\n=== 统计查询 ===")

	var count int
	var avgAge float64
	var totalBalance float64

	db.QueryRow("SELECT COUNT(*), AVG(age), SUM(balance) FROM users").
		Scan(&count, &avgAge, &totalBalance)

	fmt.Printf("总用户数: %d\n", count)
	fmt.Printf("平均年龄: %.1f\n", avgAge)
	fmt.Printf("总余额: %.2f\n", totalBalance)

	// 清理
	os.Remove("test.db")
	fmt.Println("\n测试数据库已清理")
}
