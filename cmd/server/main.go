package main

import (
	"log"
	"net/http"

	"golangDemo/internal/config"
	"golangDemo/internal/httpapi"
)

func main() {
	cfg := config.Load()
	addr := ":" + cfg.Port

	log.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, httpapi.Handler()); err != nil {
		log.Fatal(err)
	}
}
