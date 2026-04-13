package main

import "fmt"

func main() {
	fmt.Println("If Else")

	numero := 10

	if numero > 15 {
		fmt.Println("O número é maior que 15")
	} else {
		fmt.Println("O número é menor ou igual a 15")
	}

	if outroNumero := numero; outroNumero > 0 {
		fmt.Println("O número é positivo")
	} else if outroNumero < 0 {
		fmt.Println("O número é negativo")
	} else {
		fmt.Println("O número é zero")
	}

	// fmt.Println(outroNumero) // Variável outroNumero não é acessível aqui, pois foi declarada dentro do if
}
