package main

import (
	"errors"
	"fmt"
)

func main() {
	// Inteiros
	var numero int64 = -1000000000
	fmt.Println(numero)

	var numero2 uint32 = 1000000
	fmt.Println(numero2)

	var numero3 rune = 12345
	fmt.Println(numero3)

	var numero4 byte = 123
	fmt.Println(numero4)
	// Fim numeros inteiros

	// Numeros reais
	var numeroReal float32 = 3.14
	fmt.Println(numeroReal)

	var numeroReal2 float64 = 3.141592653589793
	fmt.Println(numeroReal2)

	numeroReal3 := 2.71828
	fmt.Println(numeroReal3)
	// Fim numeros reais

	// Strings
	var texto string = "Texto"
	fmt.Println(texto)

	texto2 := "Texto 2"
	fmt.Println(texto2)

	char := 'A'
	fmt.Println(char)
	// Fim strings

	var texto3 string
	fmt.Println(texto3) // String vazia

	var numero5 int
	fmt.Println(numero5) // 0

	// Booleanos
	var booleano bool = true
	fmt.Println(booleano)

	var booleano2 bool
	fmt.Println(booleano2) // false
	// Fim booleanos

	// Erro
	var err error
	fmt.Println(err) // nil

	var err2 error = errors.New("Erro interno")
	fmt.Println(err2)
	// Fim erro
}
