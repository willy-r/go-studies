Testes em go são criados em outras pastas com o padrão `*_test.go`

As funções de teste começam com `Test*` e possuem o parametro da função `t *testing.T`:

```go
func TestTipoDeEndereco(t *testing.T) {
	enderecoParaTeste := "Avenida Paulista"
	tipoDeEnderecoEsperado := "Avenida"
	tipoDeEnderecoObtido := TipoDeEndereco(enderecoParaTeste)

	if tipoDeEnderecoObtido != tipoDeEnderecoEsperado {
		t.Errorf("Tipo de endereço obtido: %s, Tipo de endereço esperado: %s", tipoDeEnderecoObtido, tipoDeEnderecoEsperado)
	}
}
```

Para rodar, vá para a pasta que possui os testes e rode: `go test`, basicamente é para o Go entrar em todos os pacotes do módulo e executar os testes de todo mundo

Dicas:

- Para executar todos os testes do módulo: `go test ./...`
- Para rodar em modo verboso: `go test -v`
- Para rodar os testes em paralelo, colocar no arquivo do teste: `t.Parallel()`
- Para ver a cobertura dos testes: `go test --cover`
- Para ter mais detalhes sobre a cobertura de testes: `go test --coverprofile cobertura.txt` e pós gerar, para ler o arquivo usar o comando: `go tool cover --func=cobertura.txt` ou `go tool cover --html=cobertura.txt`

Forma mais avançada para organizar os testes:

```go
func TestArea(t *testing.T) {
	t.Run("Retângulo", func(t *testing.T) {

	})

	t.Run("Circulo", func(t *testing.T) {

	})
}
```
