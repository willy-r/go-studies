Funções

Funções em Go podem ter parametros e retornos, exemplo:

```go
func somar(n1 int8, n2 int8) int8 {
	return n1 + n2
}
```

Variável do tipo função

```go
var f = func() {
    fmt.Println("Função f")
}
f()
```

Função com mais de 1 retorno

```go
func calculosMatematicos(n1, n2 int8) (int8, int8) {
    soma := n1 + n2
    subtracao := n1 - n2
    return soma, subtracao
}
```
