package main

import (
	"fmt"
	"io/fs"
	"log"
	"math/rand/v2"
	"net/http"
	"strings"

	"sk-go-backend/ui"

	"github.com/gin-gonic/gin"
)

func main() {
	f := getFileSystem()

	// Create a Gin engine
	r := gin.Default()

	// Define an API route
	api := r.Group("/api")
	api.GET("/ping", func(c *gin.Context) {
		value := rand.Int()
		c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("Pong: %d!", value)})
	})

	// Serve static files and fallback for SPA
	r.Use(spaFileHandler(f))

	// Run the server on port 8080
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

func spaFileHandler(httpFS http.FileSystem) gin.HandlerFunc {
	fileServer := http.FileServer(httpFS)
	return func(c *gin.Context) {
		path := c.Request.URL.Path

		// Bypass the handler for API requests
		if strings.HasPrefix(path, "/api") {
			c.Next()
			return
		}

		// Try to serve the exact file
		if _, err := httpFS.Open(path); err == nil {
			fileServer.ServeHTTP(c.Writer, c.Request)
			return
		}

		// Fallback to serving index.html for SPA
		c.Request.URL.Path = "/"
		fileServer.ServeHTTP(c.Writer, c.Request)
		c.Request.URL.Path = path // Restore the original path
	}
}

// getFileSystem retrieves the embedded filesystem for serving static files
func getFileSystem() http.FileSystem {
	fSys, err := fs.Sub(ui.Fs, "build") // Extract the "build" directory from the embedded filesystem
	if err != nil {
		panic(err)
	}
	return http.FS(fSys)
}
