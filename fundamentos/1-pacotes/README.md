Pacotes precisam de módulo

Para criar um módulo `go mod init <nome-do-modulo>`

Isso vai gerar o arquivo `go.mod`, exemplo do arquivo gerado:

```
module modulo

go 1.26.1
```

Ele é o arquivo parecido com o `package.json` no Node.js, ele centraliza todas as dependências do projeto, como libs externas, o nome, versão, etc

Ao rodar o comando `go build` na pasta do módulo, ele gera um arquivo binário com o nome do módulo, com todo o código compilado dentro dele, o projeto pode ser rodado a partir dele por exemplo `./modulo`

> Se uma função de outro pacote começar com a letra minúscula, ela só vai ser visível no pacote que ela está, se começa com maiuscúla, ela poderá ser exportada entre os pacotes

Funções que vão ser exportadas podem ter um comentário acima delas para explicar o que elas fazem

Pacotes externos

Para instalar, ir na mesma pasta que está o módulo e rodar o comando `go get <url-do-pacote>`

Para remover dependências q n estão sendo utilizadas, rodar o comando `go mod tidy`
