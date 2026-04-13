package main

import "fmt"

var n int

// Essa função init é uma função especial em Go que é executada automaticamente antes da função main.
// Ela é usada para inicializar variáveis, configurar o ambiente ou realizar qualquer configuração necessária antes do início da execução do programa.
// Você pode ter várias funções init em um mesmo pacote, e elas serão executadas na ordem em que aparecem no código.
func init() {
	fmt.Println("Função init sendo executada")
	n = 10
}

func main() {
	fmt.Println("Função main sendo executada")
	fmt.Println(n)
}
