package main

import "fmt"

func main() {
	// Operadores Aritméticos
	soma := 10 + 5
	subtracao := 10 - 5
	multiplicacao := 10 * 5
	divisao := 10 / 5
	resto := 10 % 3

	fmt.Println(soma, subtracao, multiplicacao, divisao, resto)

	// Isso não é possível, pois os tipos são diferentes. O Go não realiza conversão automática de tipos.
	var num1 int16 = 10
	var num2 int16 = 25
	soma2 := num1 + num2
	fmt.Println(soma2)
	// Fim dos aritméticos

	// Operadores de Atribuição
	var variavel int = 10
	variavel2 := 20
	fmt.Println(variavel, variavel2)
	// Fim dos operadores de atribuição

	// Operadores relacionais
	fmt.Println(10 > 5)   // true
	fmt.Println(10 < 5)   // false
	fmt.Println(10 >= 11) // false
	fmt.Println(10 <= 5)  // false
	fmt.Println(10 == 11) // false
	fmt.Println(10 != 5)  // true
	// Fim dos operadores relacionais

	// Operadores Lógicos
	fmt.Println(true && false) // false
	fmt.Println(true || false) // true
	fmt.Println(!true)         // false
	// Fim dos operadores lógicos

	// Operadores unários
	num := 10
	num++
	fmt.Println(num) // 11
	num += 2
	fmt.Println(num) // 12
	num--
	fmt.Println(num) // 11
	num -= 2
	fmt.Println(num) // 10
	// Fim dos operadores unários

	// Operadores ternários
	// Go não possui um operador ternário, mas podemos usar uma estrutura condicional simples para obter o mesmo resultado.
	idade := 18
	var resultado string
	if idade >= 18 {
		resultado = "Maior de idade"
	} else {
		resultado = "Menor de idade"
	}
	fmt.Println(resultado)
}
