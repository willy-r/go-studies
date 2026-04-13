package main

import "fmt"

// Retornar a soma de dois números inteiros utilizando uma função.
func somar(n1 int8, n2 int8) int8 {
	return n1 + n2
}

// Retornar a soma e a subtração de dois números inteiros utilizando uma função.
func calculosMatematicos(n1, n2 int8) (int8, int8) {
	soma := n1 + n2
	subtracao := n1 - n2
	return soma, subtracao
}

func main() {
	soma := somar(10, 20)
	fmt.Println(soma)

	var f = func(txt string) string {
		fmt.Println(txt)
		return txt
	}
	result := f("Função f")
	fmt.Println(result)

	resultadoSoma, _ := calculosMatematicos(10, 15)
	fmt.Println("Soma:", resultadoSoma)
}
