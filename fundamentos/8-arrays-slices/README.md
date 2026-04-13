Arrays e slices

Arrays

Uma lista de valores, uma variável q guarda uma série de valores

Sintaxe básica

```go
var array1 [5]int
// [5] -> tamanho do array

// Acessar posição
array1[0] = "Posição 1"
array1[1] = "Posição 2"
array1[2] = "Posição 3"
array1[3] = "Posição 4"
array1[4] = "Posição 5"

array2 := [5]string{"Posição 1", "Posição 2", "Posição 3", "Posição 4", "Posição 5"}

array3 := [...]int{1, 2, 3, 4, 5}
```

- Todos os itens de 1 array precisam ser do mesmo tipo, não dá para misturar tipos em um array
- É obrigatório especificar o tamanho do array
- O array é mt inflexível
- Ele n é mt utilizado no Go, preferindo o slice

Slices

Sintaxe básica

```go
slice := []int{10, 11, 23, 13, 14, 16}
```

- Tem o tamanho dinâmico, pode mudar quando quiser
- Todos os itens precisam ser do mesmo tipo

Arrays internos
