package main

import (
	"fmt"
	"math"
)

// Interfaces são um tipo de dado que define um conjunto de métodos que um tipo deve implementar.
// Elas permitem que diferentes tipos sejam tratados de forma uniforme, desde que implementem os mesmos métodos.
// Em Go, as interfaces são implementadas implicitamente, ou seja, um tipo é considerado como implementando uma interface se ele tiver os métodos necessários.

// Neste exemplo, temos uma interface chamada "forma" que não tem métodos definidos.
// Isso significa que qualquer tipo pode ser considerado como implementando a interface "forma", desde que seja usado de forma adequada.
// Interfaces só podem ser usadas para definir um conjunto de métodos, e não podem conter campos ou variáveis.

type forma interface {
	area() float64
}

func escreverArea(f forma) {
	fmt.Printf("A área da forma é: %.2f\n", f.area())
}

type retangulo struct {
	altura  float64
	largura float64
}

func (r retangulo) area() float64 {
	return r.altura * r.largura
}

type circulo struct {
	raio float64
}

func (c circulo) area() float64 {
	return math.Pi * math.Pow(c.raio, 2)
}

func main() {
	r := retangulo{altura: 10, largura: 15}
	escreverArea(r)

	c := circulo{raio: 10}
	escreverArea(c)
}
