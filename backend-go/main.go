package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID        int    `json:"id"`
	StudentID string `json:"student_id"`
	Name      string `json:"name"`
	Password  string `json:"-"`
}

type Item struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	TotalQty     int    `json:"total_qty"`
	AvailableQty int    `json:"available_qty"`
}

type BorrowRecord struct {
	ID         int            `json:"id"`
	UserID     int            `json:"user_id"`
	UserName   string         `json:"user_name"`
	ItemName   string         `json:"item_name"`
	BorrowDate sql.NullString `json:"borrow_date"`
	ReturnDate sql.NullString `json:"return_date"`
	Status     string         `json:"status"`
}

var db *sql.DB

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func main() {
	dbHost := getEnv("DB_HOST", "127.0.0.1")
	dbPort := getEnv("DB_PORT", "3307")
	dbUser := getEnv("DB_USER", "root")
	dbPassword := getEnv("DB_PASSWORD", "rootpassword")
	dbName := getEnv("DB_NAME", "borrow_system")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("เปิดการเชื่อมต่อฐานข้อมูลไม่สำเร็จ:", err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal("ติดต่อ MySQL ไม่ได้:", err)
	}
	log.Println("เชื่อมต่อ MySQL (borrow_system) ด้วย Go สำเร็จแล้ว!")

	r := gin.Default()
	r.Use(cors.Default())

	r.POST("/api/login", func(c *gin.Context) {
		var req struct {
			StudentID string `json:"student_id"`
			Password  string `json:"password"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "ข้อมูลไม่ถูกต้อง"})
			return
		}

		var u User
		err := db.QueryRow(
			"SELECT id, student_id, name, password FROM users WHERE student_id = ?",
			req.StudentID,
		).Scan(&u.ID, &u.StudentID, &u.Name, &u.Password)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "ไม่พบรหัสนักศึกษานี้"})
			return
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "รหัสผ่านไม่ถูกต้อง"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "เข้าสู่ระบบสำเร็จ", "user": u})
	})

	r.POST("/api/register", func(c *gin.Context) {
		var req struct {
			StudentID string `json:"student_id"`
			Name      string `json:"name"`
			Password  string `json:"password"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "ข้อมูลไม่ถูกต้อง"})
			return
		}

		hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "เข้ารหัสรหัสผ่านไม่สำเร็จ"})
			return
		}

		_, err = db.Exec(
			"INSERT INTO users (student_id, name, password) VALUES (?, ?, ?)",
			req.StudentID, req.Name, string(hashed),
		)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "สมัครไม่สำเร็จ (รหัสนักศึกษาอาจซ้ำ)"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "สมัครสมาชิกสำเร็จ!"})
	})

	r.GET("/api/items", func(c *gin.Context) {
		rows, err := db.Query("SELECT id, name, total_qty, available_qty FROM items")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		items := []Item{}
		for rows.Next() {
			var item Item
			if err := rows.Scan(&item.ID, &item.Name, &item.TotalQty, &item.AvailableQty); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			items = append(items, item)
		}
		c.JSON(http.StatusOK, items)
	})

	r.GET("/api/records", func(c *gin.Context) {
		query := `
			SELECT r.id, r.user_id, u.name AS user_name, i.name AS item_name,
			       r.borrow_date, r.return_date, r.status
			FROM borrow_records r
			JOIN users u ON r.user_id = u.id
			JOIN items i ON r.item_id = i.id
			ORDER BY r.id DESC
		`
		rows, err := db.Query(query)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		records := []BorrowRecord{}
		for rows.Next() {
			var rec BorrowRecord
			if err := rows.Scan(&rec.ID, &rec.UserID, &rec.UserName, &rec.ItemName, &rec.BorrowDate, &rec.ReturnDate, &rec.Status); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			records = append(records, rec)
		}
		c.JSON(http.StatusOK, records)
	})

	r.POST("/api/borrow", func(c *gin.Context) {
		var req struct {
			UserID int `json:"user_id"`
			ItemID int `json:"item_id"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "ข้อมูลไม่ถูกต้อง"})
			return
		}

		tx, err := db.Begin()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}
		defer tx.Rollback()

		res, err := tx.Exec("UPDATE items SET available_qty = available_qty - 1 WHERE id = ? AND available_qty > 0", req.ItemID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"message": "อุปกรณ์หมดแล้ว"})
			return
		}

		_, err = tx.Exec("INSERT INTO borrow_records (user_id, item_id, status) VALUES (?, ?, 'borrowed')", req.UserID, req.ItemID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		if err := tx.Commit(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "ยืมอุปกรณ์สำเร็จ"})
	})

	r.PUT("/api/return/:id", func(c *gin.Context) {
		recordID := c.Param("id")
		var req struct {
			UserID int `json:"user_id"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "ข้อมูลไม่ถูกต้อง"})
			return
		}

		tx, err := db.Begin()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}
		defer tx.Rollback()

		var itemID int
		err = tx.QueryRow(
			"SELECT item_id FROM borrow_records WHERE id = ? AND user_id = ? AND status = 'borrowed'",
			recordID, req.UserID,
		).Scan(&itemID)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusBadRequest, gin.H{"message": "ไม่พบรายการที่กำลังยืมอยู่"})
			return
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		_, err = tx.Exec("UPDATE borrow_records SET status = 'returned', return_date = NOW() WHERE id = ?", recordID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		_, err = tx.Exec("UPDATE items SET available_qty = available_qty + 1 WHERE id = ?", itemID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		if err := tx.Commit(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "คืนอุปกรณ์สำเร็จ"})
	})

	log.Println("Go Server รันอยู่ที่ http://localhost:8080")
	r.Run(":8080")
}
