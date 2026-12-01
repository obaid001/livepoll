package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func registerFrontend(router *gin.Engine) {

	distPath := os.Getenv("FRONTEND_DIST")

	if distPath == "" {
		distPath = "../frontend/dist"
	}

	indexPath := filepath.Join(distPath, "index.html")

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Live Polling Backend is running",
			"status":  "success",
		})
	})

	if _, err := os.Stat(indexPath); err != nil {
		log.Println("Frontend build not found")

		router.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Live Polling Backend is running",
			})
		})

		return
	}

	router.Static(
		"/assets",
		filepath.Join(distPath, "assets"),
	)

	router.StaticFile(
		"/favicon.svg",
		filepath.Join(distPath, "favicon.svg"),
	)

	router.StaticFile(
		"/icons.svg",
		filepath.Join(distPath, "icons.svg"),
	)

	router.GET("/", func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache")
		c.File(indexPath)
	})

	log.Println("Production frontend configured successfully!")
}