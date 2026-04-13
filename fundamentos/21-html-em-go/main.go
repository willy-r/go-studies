package main

import (
	"fmt"
	"log"
	"net/http"
	"text/template"
)

var templates *template.Template

type user struct {
	Name  string
	Email string
}

func main() {
	// Carrega todos os templates .html
	templates = template.Must(template.ParseGlob("*.html"))

	http.HandleFunc("/home", func(w http.ResponseWriter, r *http.Request) {
		u := user{"João", "joao.pedro@gmail.com"}
		templates.ExecuteTemplate(w, "home.html", u)
	})

	fmt.Println("Escutando na porta :5001")
	log.Fatal(http.ListenAndServe(":5001", nil))
}
