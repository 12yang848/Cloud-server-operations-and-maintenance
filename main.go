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

const apiToken = "blog-secret-token-2026"

type Post struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

var db *sql.DB

func main() {
	dbPass := os.Getenv("MYSQL_PASSWORD")
	if dbPass == "" {
		dbPass = "LuYang@2026"
	}

	// 先不指定数据库名，避免首次建库前 Ping 报 Unknown database
	dsn := fmt.Sprintf("root:%s@tcp(my-mysql:3306)/?charset=utf8mb4&collation=utf8mb4_unicode_ci&parseTime=True", dbPass)

	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("数据库连接初始化失败: ", err)
	}
	defer db.Close()

	// 等待 MySQL 启动并重试连接
	connected := false
	for i := 0; i < 10; i++ {
		if err := db.Ping(); err == nil {
			connected = true
			break
		}
		fmt.Printf("等待数据库启动中... (第 %d 次重试)\n", i+1)
		time.Sleep(3 * time.Second)
	}
	if !connected {
		log.Fatal("无法连通数据库，请检查网络或密码")
	}

	// 自动建库建表，强制 utf8mb4
	if _, err := db.Exec("CREATE DATABASE IF NOT EXISTS blog_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"); err != nil {
		log.Fatal("建库失败: ", err)
	}
	if _, err := db.Exec("USE blog_db;"); err != nil {
		log.Fatal("切换数据库失败: ", err)
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS posts (
		id INT AUTO_INCREMENT PRIMARY KEY,
		title VARCHAR(255) NOT NULL,
		content TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`); err != nil {
		log.Fatal("建表失败: ", err)
	}

	http.HandleFunc("/api/posts", handlePosts)

	fmt.Println("Go 后端服务已启动，监听端口 :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handlePosts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.Header().Set("Content-Type", "application/json")

	// 处理浏览器预检请求
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if r.Method == http.MethodGet {
		rows, err := db.Query("SELECT id, title, content, created_at FROM posts ORDER BY id DESC")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var posts []Post
		for rows.Next() {
			var p Post
			var t time.Time
			if err := rows.Scan(&p.ID, &p.Title, &p.Content, &t); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			p.CreatedAt = t.Format("2006-01-02")
			posts = append(posts, p)
		}
		json.NewEncoder(w).Encode(posts)
		return
	}

	if r.Method == http.MethodPost {
		// Token 鉴权
		if r.Header.Get("Authorization") != "Bearer "+apiToken {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "读取请求体失败", http.StatusBadRequest)
			return
		}

		var newPost Post
		if err := json.Unmarshal(body, &newPost); err != nil {
			http.Error(w, "参数格式错误", http.StatusBadRequest)
			return
		}

		if newPost.Title == "" || newPost.Content == "" {
			http.Error(w, "标题和正文不能为空", http.StatusBadRequest)
			return
		}

		_, err = db.Exec("INSERT INTO posts (title, content) VALUES (?, ?)", newPost.Title, newPost.Content)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"msg": "发布成功"})
		return
	}

	http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
}