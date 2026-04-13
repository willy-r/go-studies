package main

import (
	"fmt"
)

func main() {
	canal := make(chan string, 2) // Canal com buffer de tamanho 2
	canal <- "Olá, mundo!"
	canal <- "Bem-vindo ao Go!"
	// canal <- "Este texto não será enviado porque o buffer está cheio!" // Isso causará um bloqueio, pois o buffer está cheio

	for mensagem := range canal {
		fmt.Println(mensagem)
	}
}
