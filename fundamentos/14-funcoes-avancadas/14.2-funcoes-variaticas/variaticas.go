package main

import "fmt"

func soma(numeros ...int) int {
	total := 0
	for _, numero := range numeros {
		total += numero
	}
	return total
}

func escrever(texto string, numeros ...int) {
	for _, numero := range numeros {
		fmt.Printf("%s %d\n", texto, numero)
	}
}

func main() {
	resultado := soma(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	fmt.Println("A soma dos números é:", resultado)
	escrever("Número:", 1, 2, 3, 4, 5)
}
