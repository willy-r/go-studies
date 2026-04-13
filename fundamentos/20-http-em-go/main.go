package main

import (
	"log"
	"net/http"
)

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Olá, Mundo!"))
}

func users(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Carrega página de usuários!"))
}

func main() {
	// HTTP é um protocolo de comunicação - base da comunicação web
	// É baseado em Cliente - Servidor
	// Request - Response
	// Rotas - URI e Método

	http.HandleFunc("/home", home)
	http.HandleFunc("/users", users)

	log.Fatal(http.ListenAndServe(":5000", nil))
}
