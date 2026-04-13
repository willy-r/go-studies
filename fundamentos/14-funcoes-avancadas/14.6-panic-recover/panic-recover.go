package main

import "fmt"

func recuperarExecucao() {
	if r := recover(); r != nil {
		fmt.Println("Recuperando da execução:", r)
	}
}

func alunoEstaAprovado(n1, n2 float64) bool {
	defer recuperarExecucao()

	media := (n1 + n2) / 2

	if media > 6 {
		return true
	} else if media < 6 {
		return false
	}

	// Panic é uma função que interrompe a execução do programa e exibe uma mensagem de erro.
	// Ela é usada para indicar situações de erro que não podem ser tratadas de forma normal.
	// Ela chama funções de limpeza (defer) antes de encerrar o programa, permitindo que recursos sejam liberados adequadamente.
	// A não ser que recover seja usado para capturar o pânico, o programa será encerrado imediatamente após a chamada de panic.
	panic("A média é exatamente 6!")
}

func main() {
	fmt.Println(alunoEstaAprovado(6, 6))
	fmt.Println("Pós execução")
}
