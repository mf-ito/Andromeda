package controllers

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// HandleFive は /five エンドポイントを処理するコントローラー
func HandleUser(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"endpoint": "/user",
		"message":  "User",
	})
}
