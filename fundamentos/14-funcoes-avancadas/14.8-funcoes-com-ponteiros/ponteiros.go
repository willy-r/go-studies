package main

import "fmt"

func inverterSinal(numero int) int {
	return numero * -1
}

func inverterSinalPonteiro(numero *int) {
	// Desreferenciando o ponteiro para acessar o valor original e invertê-lo
	*numero = *numero * -1
}

func main() {
	numero := 10
	numeroInvertido := inverterSinal(numero)

	fmt.Println("Número original:", numero)
	fmt.Println("Número invertido:", numeroInvertido)

	novoNumero := 40
	fmt.Println("Número original:", novoNumero)
	inverterSinalPonteiro(&novoNumero) // Passando o endereço do novoNumero para a função
	fmt.Println("Número invertido usando ponteiro:", novoNumero)
	fmt.Println("Número original após inverter com ponteiro:", novoNumero)

}
