package main

import (
	"fmt"
	"frontend/src/config"
	"frontend/src/cookies"
	"frontend/src/router"
	"frontend/src/utils"
	"log"
	"net/http"
)

func main() {
	config.Load()
	cookies.Configure()
	utils.LoadTemplates()

	r := router.Generate()

	port := fmt.Sprintf(":%d", config.AppPort)
	fmt.Printf("Frontend listening on port %s\n", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf("%s", port), r))
}
