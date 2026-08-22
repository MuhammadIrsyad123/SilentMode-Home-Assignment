package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

var (
	downloadTasks   = make(map[string]bool)
	connectedClient = make(map[string]time.Time)
	tasksMu         sync.Mutex
)

func main() {
	e := echo.New()
	e.Use(middleware.Logger())

	// Checking whether request is being made. Client check for every 2 secs
	e.GET("/check/:clientId", func(c echo.Context) error {
		clientID := c.Param("clientId")

		tasksMu.Lock()
		connectedClient[clientID] = time.Now()

		shouldDownload := downloadTasks[clientID]

		if shouldDownload {
			downloadTasks[clientID] = false
		}

		tasksMu.Unlock()

		if shouldDownload {
			return c.String(http.StatusOK, "START_DOWNLOAD")
		}
		return c.String(http.StatusOK, "IDLE")
	})

	// This is to download via browser. You can send http request to trigger the api. Otherwise, you can download the file using CLI
	e.GET("/trigger/:clientId", func(c echo.Context) error {
		clientID := c.Param("clientId")
		
		if !validClient(clientID) {
			return c.String(http.StatusOK, "Client does not exist!")
		}

		tasksMu.Lock()
		downloadTasks[clientID] = true // Set the flag to true
		tasksMu.Unlock()

		return c.JSON(http.StatusOK, map[string]string{
			"status":  "success",
			"message": fmt.Sprintf("Download task queued for %s.", clientID),
		})
	})

	// For client. To client will call this API if server wants to download the file
	e.POST("/upload/:clientId", func(c echo.Context) error {
		clientID := c.Param("clientId")

		if !validClient(clientID) {
			return c.String(http.StatusOK, "Client does not exist!")
		}

		fmt.Printf("[SERVER] Downloading stream from client %s...\n", clientID)

		outFile, err := os.Create(fmt.Sprintf("./download/downloaded_%s.bin", clientID))
		if err != nil {
			return err
		}
		defer outFile.Close()

		bytesWritten, err := io.Copy(outFile, c.Request().Body)
		if err != nil {
			return err
		}

		fmt.Printf("[SERVER] Success! Saved %d bytes into server directory.\n", bytesWritten)
		return c.String(http.StatusOK, "Done")
	})

	e.Logger.Fatal(e.Start(":6767"))

}

func validClient(clientID string) bool {
	lastSeen, exists := connectedClient[clientID]
	if !exists || time.Since(lastSeen) > 5*time.Second {
		return false
	}
	return true
}
