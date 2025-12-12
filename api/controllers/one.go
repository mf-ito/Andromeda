package controllers

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// HandleOne は /api/one エンドポイントを処理するコントローラー
func HandleOne(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"endpoint": "/api/one",
		"message":  "Endpoint One is responding!",
	})
}
