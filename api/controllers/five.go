package controllers

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// HandleFive は /five エンドポイントを処理するコントローラー
func HandleFive(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"endpoint": "/five",
		"message":  "Endpoint five is responding!",
	})
}
