package main

import (
	"backend/src/config"
	"backend/src/router"
	"fmt"
	"log"
	"net/http"
)

func main() {
	config.Load()

	r := router.Generate()

	port := fmt.Sprintf(":%d", config.ApiPort)
	fmt.Printf("API listening on port %s\n", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf("%s", port), r))
}
