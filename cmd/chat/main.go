// Placeholder: chỉ có /health để compose chạy được. Thay bằng Gin khi bắt đầu bước 1.
package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok\n"))
	})
	log.Printf("chat listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
