package main

import (
	"fmt"
	"modulo/auxiliar"

	"github.com/badoux/checkmail"
)

func main() {
	fmt.Println("Escrevendo no arquivo main.go")
	auxiliar.Escrever()

	err := checkmail.ValidateFormat("123")
	fmt.Println(err)
}
