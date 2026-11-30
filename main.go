package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type Post struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

var db *sql.DB

func main() {
	// 1. 从环境变量读取 MySQL 密码（如果是本地直接跑，用默认密码）
	dbPass := os.Getenv("MYSQL_PASSWORD")
	if dbPass == "" {
		dbPass = "YOU_PASSWORD"
	}

	// 2. 连接数据库（利用 Docker 内部网络，直接连 my-mysql）
	dsn := fmt.Sprintf("root:%s@tcp(my-mysql:3306)/blog_db?charset=utf8mb4&collation=utf8mb4_unicode_ci&parseTime=True", dbPass)
	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("数据库连接初始化失败: ", err)
	}
	defer db.Close()

	// 3. 测试连接
	for i := 0; i < 10; i++ {
		if err := db.Ping(); err == nil {
			break
		}
		fmt.Printf("等待数据库启动中... (第 %d 次重试)\n", i+1)
		time.Sleep(3 * time.Second)
	}

	// 4. 自动建库建表
	_, err = db.Exec("CREATE DATABASE IF NOT EXISTS blog_db;")
	if err != nil {
		log.Fatal(err)
	}
	_, err = db.Exec("USE blog_db;")
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS posts (
		id INT AUTO_INCREMENT PRIMARY KEY,
		title VARCHAR(255) NOT NULL,
		content TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`)
	if err != nil {
		log.Fatal(err)
	}

	// 5. 注册路由
	http.HandleFunc("/api/posts", handlePosts)

	fmt.Println("Go 后端服务已启动，监听端口 :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handlePosts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodGet {
		rows, err := db.Query("SELECT id, title, content, created_at FROM posts ORDER BY id DESC")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()

		var posts []Post
		for rows.Next() {
			var p Post
			var t time.Time
			rows.Scan(&p.ID, &p.Title, &p.Content, &t)
			p.CreatedAt = t.Format("2006-01-02")
			posts = append(posts, p)
		}
		json.NewEncoder(w).Encode(posts)
		return
	}

	if r.Method == http.MethodPost {
		body, _ := io.ReadAll(r.Body)
		var newPost Post
		if err := json.Unmarshal(body, &newPost); err != nil {
			http.Error(w, "参数格式错误", 400)
			return
		}

		_, err := db.Exec("INSERT INTO posts (title, content) VALUES (?, ?)", newPost.Title, newPost.Content)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"msg": "发布成功"})
		return
	}
}