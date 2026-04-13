package main

import "fmt"

func fibonacci(posicao int) int {
	if posicao <= 1 {
		return posicao
	}

	return fibonacci(posicao-2) + fibonacci(posicao-1)
}

// Worker é uma função que recebe um canal de tarefas e um canal de resultados. Ela processa as tarefas e envia os resultados de volta.
// Cada canal é unidirecional: tarefas é um canal de leitura (recebe tarefas) e resultados é um canal de escrita (envia resultados).
func worker(tarefas <-chan int, resultados chan<- int) {
	for numero := range tarefas {
		resultados <- fibonacci(numero)
	}
}

func main() {
	tarefas := make(chan int, 45)    // Canal para enviar as posições da sequência de Fibonacci
	resultados := make(chan int, 45) // Canal para receber os resultados

	go worker(tarefas, resultados)
	go worker(tarefas, resultados) // Inicia um segundo worker para processar as tarefas em paralelo
	go worker(tarefas, resultados)
	go worker(tarefas, resultados)

	for i := range 45 {
		tarefas <- i // Envia as posições para o worker processar
	}
	close(tarefas)

	for i := range 45 {
		fmt.Printf("Fibonacci(%d) = %d\n", i+1, <-resultados) // Recebe e imprime os resultados
	}
}
