package controllers

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// HandleOne は /one エンドポイントを処理するコントローラー
func HandleThree(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"endpoint": "/three",
		"message":  "Endpoint three is responding!",
	})
}
