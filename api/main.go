package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/labstack/echo/v4"

	"myapp/api/controllers"
)

func main() {
	e := echo.New()

	// 従来のルーティング
	e.GET("/api/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok", "service": "api_server"})
	})
	e.GET("/api/db-check", dbCheckHandler)

	// --- 新規エンドポイントの登録 ---
	// Nginxの設定に合わせ、/api/ から始まるルートを登録
	e.GET("/api/one", controllers.HandleOne)
	e.GET("/api/two", controllers.HandleTwo)
	e.GET("/api/three", controllers.HandleThree)
	e.GET("/api/four", controllers.HandleFour)
	e.GET("/api/five", controllers.HandleFive)
	e.GET("/api/user", controllers.HandleUser)
	// --------------------------------

	e.Logger.Fatal(e.Start(":8080"))
}

func dbCheckHandler(c echo.Context) error {
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dbName := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:3306)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPass, dbHost, dbName)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"status":  "error",
			"message": "DB接続設定エラー: " + err.Error(),
		})
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"status":  "error",
			"message": "DB疎通失敗: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"status":  "ok",
		"message": "DB (MySQL) への接続に成功しました",
	})
}
