package enderecos

import "strings"

// TipoDeEndereco recebe um endereço como string e retorna o tipo de endereço (rua, avenida, alameda, estrada ou rodovia) ou "Tipo inválido" se o tipo não for reconhecido.
func TipoDeEndereco(endereco string) string {
	tiposValidos := []string{"rua", "avenida", "alameda", "estrada", "rodovia"}
	enderecoMinusculo := strings.ToLower(endereco)
	primeiraPalavra := strings.Split(enderecoMinusculo, " ")[0]

	enderecoValido := false
	for _, tipo := range tiposValidos {
		if primeiraPalavra == tipo {
			enderecoValido = true
			break
		}
	}

	if enderecoValido {
		return strings.Title(primeiraPalavra)
	}

	return "Tipo inválido"
}
