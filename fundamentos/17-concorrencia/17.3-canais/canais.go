package main

import (
	"fmt"
	"time"
)

// Um canal é um recurso que permite a comunicação entre goroutines, ou seja, ele é usado para enviar e receber valores entre as goroutines.
// Ele é criado usando a função make e pode ser do tipo unidirecional (apenas para envio ou apenas para recebimento)
// ou bidirecional (para envio e recebimento).

func escrever(texto string, canal chan string) {
	for i := 0; i < 5; i++ {
		canal <- texto // Envia o texto para o canal, "enviando"
		time.Sleep(time.Second)
	}
	close(canal) // Fecha o canal após enviar todas as mensagens
}

func main() {
	canal := make(chan string) // Só poderá trafegar string
	go escrever("Olá, mundo!", canal)

	// for {
	// 	mensagem, aberto := <-canal // O canal espera receber um valor, "recebendo"
	// 	if !aberto {                // Verifica se o canal foi fechado
	// 		break
	// 	}
	// 	fmt.Println(mensagem)
	// }

	for mensagem := range canal { // Outra forma de receber mensagens do canal, usando range
		fmt.Println(mensagem)
	}

	fmt.Println("Fim do programa")
}
