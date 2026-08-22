package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	ClientID     = "Irsyad01"
	CheckURL     = "http://localhost:6767/check/" + ClientID
	UploadURL    = "http://localhost:6767/upload/" + ClientID
	LocalFileLoc = "./assets/100MB.bin"
)

func main() {
	fmt.Println("[CLIENT] Worker online. Monitoring server for browser commands...")

	go func() {
		hasConnected := false
		for {
			time.Sleep(2 * time.Second)

			resp, err := http.Get(CheckURL)
			if err != nil {
				fmt.Println("[CLIENT] Server unreachable, retrying...")
				hasConnected = false
				continue
			}

			if !hasConnected {
				hasConnected = true
				fmt.Println("[CLIENT] Connected to the server!")
			}

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				fmt.Println("[CLIENT] Error while receiving response from server")
			}

			resp.Body.Close()

			if string(body) == "START_DOWNLOAD" {
				fmt.Println("[CLIENT] Browser trigger detected! Streaming 100MB file straight to server...")
				streamFileToServer()
			}
		}
	}()

	select {}

}

func streamFileToServer() {

	file, err := os.Open(LocalFileLoc)
	if err != nil {
		fmt.Printf("[CLIENT ERROR] Could not open file at %s: %v\n", LocalFileLoc, err)
		return
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		fmt.Printf("[CLIENT ERROR] Could not get the file info for %s: %v\n", file.Name(), err)
		return
	}

	req, err := http.NewRequest(http.MethodPost, UploadURL, file)
	if err != nil {
		fmt.Printf("[CLIENT ERROR] Error while sending a Post request for %s", file.Name())
		return
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.ContentLength = fileInfo.Size()

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("[CLIENT ERROR] Streaming transfer failed:", err)
		return
	}
	defer resp.Body.Close()

	fmt.Println("[CLIENT] Data stream transfer finished. Server response:", resp.Status)
}
