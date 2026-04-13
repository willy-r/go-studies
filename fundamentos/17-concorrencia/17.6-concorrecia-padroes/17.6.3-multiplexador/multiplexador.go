package main

import (
	"fmt"
	"math/rand"
	"time"
)

func multiplexar(canalDeEntrada1, canalDeEntrada2 <-chan string) <-chan string {
	canalDeSaida := make(chan string)

	go func() {
		for {
			// O select bloqueia até que uma das mensagens esteja disponível em um dos canais de entrada, garantindo que as mensagens sejam processadas assim que chegarem.
			// Isso permite que o multiplexador combine as mensagens de ambos os canais de entrada em um único canal de saída, sem se preocupar com a ordem ou o tempo de chegada das mensagens.
			// O multiplexador é útil para combinar dados de várias fontes e processá-los de maneira eficiente, especialmente quando as fontes podem produzir dados em momentos diferentes.
			// Ele é amplamente utilizado em sistemas concorrentes para gerenciar múltiplas fontes de dados e garantir que todas sejam processadas adequadamente.
			select {
			case mensagem := <-canalDeEntrada1:
				canalDeSaida <- mensagem
			case mensagem := <-canalDeEntrada2:
				canalDeSaida <- mensagem
			}
		}
	}()

	return canalDeSaida
}

func escrever(texto string) <-chan string {
	canal := make(chan string)

	go func() {
		for {
			canal <- fmt.Sprintf("Valor recebido: %s", texto)
			time.Sleep(time.Millisecond * time.Duration(rand.Intn(2000)))
		}
	}()

	return canal
}

func main() {
	canal := multiplexar(escrever("Olá, Mundo!"), escrever("Programando em Go!"))
	for range 10 {
		fmt.Println(<-canal) // Recebe e imprime os valores do canal de saída do multiplexador
	}
}
