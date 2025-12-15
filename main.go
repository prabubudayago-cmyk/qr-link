package main

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/skip2/go-qrcode"
)

func qrHandler(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" {
		http.Error(w, "ID required", http.StatusBadRequest)
		return
	}

	// Generate QR code
	qr, err := qrcode.New(path, qrcode.High)
	if err != nil {
		http.Error(w, "Failed to generate QR code", http.StatusInternalServerError)
		return
	}

	// Set content type for image
	w.Header().Set("Content-Type", "image/png")

	// Write QR code as PNG
	png, err := qr.PNG(1024)
	if err != nil {
		http.Error(w, "Failed to generate PNG", http.StatusInternalServerError)
		return
	}

	w.Write(png)
}

func main() {
	http.HandleFunc("/", qrHandler)
	fmt.Println("QR service running on :8080")
	http.ListenAndServe(":8080", nil)
}
