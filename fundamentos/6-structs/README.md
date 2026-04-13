Structs são como classes

Sintaxe básica do structfffff

```go
type usuario struct {
    nome string
    idade uint8
}
```

Declarando

```go
var u usuario
u.nome = "João"
u.idade = 30

usuario2 := usuario{"João", 30}

usuario3 := usuario{nome: "João", idade: 30}
usuario4 := usuario{nome: "João"}
```

Structs aninhados

```go
type usuario struct {
    nome string
    idade uint8
    endereco endereco
}

type endereco struct {
    logradouro string
    numero uint8
}

endereco := endereco{logradouro: "Rua A", numero: 123}
usuario2 := usuario{"João", 30, endereco}

// Para acesasr
usuario2.nome
```

GO N É ORIENTADO A OBJETOS
