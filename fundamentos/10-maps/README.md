Maps

Parecido com stucts, dicionarios em Python e objetos em JavaScript

Sintaxe

```go
usuario := map[string]string {
    "nome": "Predo",
    "sobrenome": "Silva",
}
// Para acessar
usuario["nome"]

// Deletar chave
delete(usuario, "nome")

// Adicionar
usuario["signo"] = "Sagitário"
```

- [string] é o tipo das chaves
- string fora é o tipo dos valores
- Como arrays e slices, n pode mudar o tipo
