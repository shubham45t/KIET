package main

import (
	"log"
	"net/http"

	"goshield/internal/api"
	"goshield/internal/proxy"
)

func main() {
	go api.StartAPI() // REST API for UI

	log.Println("[+] GoShield WAF running on :9000")
	log.Fatal(http.ListenAndServe(":9000", proxy.Handler()))
}
