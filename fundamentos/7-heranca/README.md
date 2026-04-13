GO N TEM CONCEITO DE HERANÇA POIS N É ORIENTADO A OBJETOS, PORÉM POSSUI FORMAS DE SIMULAR HERANÇA

Sintaxe básica

```go
type pessoa struct {
	nome      string
	sobrenome string
	idade     uint8
	altura    uint8
}

type estudante struct {
	pessoa
	curso     string
	faculdade string
}

p1 := pessoa{"João", "Silva", 30, 180}
fmt.Println(p1)

e1 := estudante{p1, "Engenharia de Software", "Universidade XYZ"}
fmt.Println(e1, e1.nome)
```
