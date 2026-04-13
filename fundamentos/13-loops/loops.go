package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Loops")
	// Go só tem o for

	// Forma básica
	i := 0

	for i < 10 {
		i++
		fmt.Println(i)
		time.Sleep(time.Second)
	}

	fmt.Println(i)

	// Forma tradicional
	for j := 0; j < 10; j += 2 {
		fmt.Println("Incrementando j", j)
		time.Sleep(time.Second)
	}

	// Forma golang iterar em array
	nomes := [3]string{"João", "Maria", "Pedro"}
	for i, nome := range nomes {
		fmt.Printf("O nome na posição %d é %s\n", i, nome)
	}

	// Iterar em string
	for i, letra := range "Golang" {
		fmt.Printf("A letra na posição %d é %c\n", i, letra)
	}

	// Iterar em map
	usuario := map[string]string{
		"nome":      "João",
		"sobrenome": "Silva",
	}
	for chave, valor := range usuario {
		fmt.Println(chave, valor)
	}

	// Loop infinito
	for {
		fmt.Println("Loop infinito")
		time.Sleep(time.Second)
	}
}
