package main

import "fmt"

type usuario struct {
	nome  string
	idade uint8
}

func (u usuario) salvar() {
	fmt.Printf("Salvando usuário %s no banco de dados\n", u.nome)
}

func (u usuario) maiorDeIdade() bool {
	return u.idade >= 18
}

func (u *usuario) fazerAniversario() {
	u.idade++
}

func main() {
	usuario1 := usuario{"João", 30}
	usuario1.salvar()

	usuario2 := usuario{"Maria", 25}
	usuario2.salvar()

	maiorDeIdade := usuario2.maiorDeIdade()
	fmt.Printf("O usuário %s é maior de idade? %t\n", usuario2.nome, maiorDeIdade)

	fmt.Printf("Idade antes do aniversário: %d\n", usuario2.idade)
	usuario2.fazerAniversario()
	fmt.Printf("Idade depois do aniversário: %d\n", usuario2.idade)
}
