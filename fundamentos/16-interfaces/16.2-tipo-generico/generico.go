package main

import "fmt"

// Interfaces genéricas são um recurso do Go que permite definir interfaces que podem ser implementadas por qualquer tipo,
// sem a necessidade de especificar os métodos que devem ser implementados.

func generica(i interface{}) {
	fmt.Println(i)
}

func main() {
	generica(10)
	generica("Olá, mundo!")
	generica(3.14)
	generica(true)
}
