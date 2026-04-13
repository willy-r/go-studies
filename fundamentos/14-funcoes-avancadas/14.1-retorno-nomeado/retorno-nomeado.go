package main

import "fmt"

func calculosMatematicos(n1, n2 int) (soma, subtracao int) {
	// N usar := para atribuir valor a variáveis nomeadas, pois isso irá criar novas variáveis locais
	soma = n1 + n2
	subtracao = n1 - n2
	return
}

func main() {
	soma, subtracao := calculosMatematicos(10, 5)
	fmt.Println("Soma:", soma)
	fmt.Println("Subtração:", subtracao)
}
