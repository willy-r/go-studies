package main

import "fmt"

// Funcões closure são funções que possuem acesso às variáveis do escopo onde foram criadas, mesmo após esse escopo ter sido encerrado.
// Elas permitem que você crie funções que "lembram" do ambiente em que foram definidas,
// o que é útil para criar funções com comportamento personalizado e para manter estado entre chamadas.

func closure() func() {
	texto := "Dentro da função closure"

	funcao := func() {
		fmt.Println(texto)
	}

	return funcao
}

func main() {
	texto := "Dentro da função main"
	fmt.Println(texto)

	funcaoNova := closure()
	funcaoNova()
}
