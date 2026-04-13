package main

import (
	"fmt"
	"time"
)

// Concorrência != paralelismo
// Concorrência: capacidade de lidar com múltiplas tarefas ao mesmo tempo
// Paralelismo: capacidade de executar múltiplas tarefas ao mesmo tempo

func escrever(texto string) {
	for {
		fmt.Println(texto)
		time.Sleep(time.Second)
	}
}

func main() {
	// A palavra-chave "go" inicia uma nova goroutine, que é uma função leve que pode ser executada concorrentemente com outras goroutines.
	// Basicamente: executa a função em paralelo, sem bloquear a execução do restante do código.
	go escrever("Olá, Mundo!")
	go escrever("Programando em Go!")
}
