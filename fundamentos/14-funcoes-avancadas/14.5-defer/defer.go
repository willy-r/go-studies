package main

import "fmt"

func funcao1() {
	fmt.Println("Executando a funcao1")
}

func funcao2() {
	fmt.Println("Executando a funcao2")
}

func alunoEstaAprovado(nota1, nota2 float32) bool {
	defer fmt.Println("Média calculada. Resultado será retornado!")

	fmt.Println("Entrando na função para verificar se o aluno está aprovado")

	media := (nota1 + nota2) / 2

	if media >= 6 {
		return true
	}

	return false
}

func main() {
	// defer é usado para adiar a execução de uma função até que a função que a chamou termine de executar.
	// Ele é útil para garantir que recursos sejam liberados ou para realizar ações de limpeza, mesmo que ocorra um erro ou uma saída antecipada da função.
	// defer funcao1()
	// funcao2()

	fmt.Println(alunoEstaAprovado(7, 8))
}
