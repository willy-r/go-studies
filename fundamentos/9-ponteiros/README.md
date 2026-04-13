Ponteiros

- Ponteiros são variáveis q vão salvar o endereço de memória de alguma coisa
- Ou seja, é uma referência de memória

Sintaxe básica

```go
var variavel3 int
var ponteiro *int

variavel3 = 100
ponteiro = &variavel3

*ponteiro // desreferenciação
```

MT USADO PARA MODIFICAR UM OBJETO SEM PRECISAR FICAR CRIANDO CÓPIAS DO MESMO
