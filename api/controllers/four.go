package controllers

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// HandleOne は /api/one エンドポイントを処理するコントローラー
func HandleFour(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"endpoint": "/api/four",
		"message":  "Endpoint four is responding!",
	})
}
