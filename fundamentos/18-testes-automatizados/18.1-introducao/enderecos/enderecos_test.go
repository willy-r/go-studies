package enderecos

import "testing"

type cenarioTeste struct {
	enderecoInserido string
	retornoEsperado  string
}

func TestTipoDeEndereco(t *testing.T) {
	t.Parallel()

	cenariosDeTeste := []cenarioTeste{
		{"Rua das Flores", "Rua"},
		{"RUA DAS FLORES", "Rua"},
		{"Avenida Paulista", "Avenida"},
		{"AVENIDA PAULISTA", "Avenida"},
		{"Alameda Santos", "Alameda"},
		{"Estrada do Sol", "Estrada"},
		{"Rodovia dos Imigrantes", "Rodovia"},
	}

	for _, cenario := range cenariosDeTeste {
		tipoEnderecoRecebido := TipoDeEndereco(cenario.enderecoInserido)
		if tipoEnderecoRecebido != cenario.retornoEsperado {
			t.Errorf("Para o endereço '%s', o tipo de endereço esperado era '%s', mas recebeu '%s'", cenario.enderecoInserido, cenario.retornoEsperado, tipoEnderecoRecebido)
		}
	}
}

func TestTipoDeEnderecoComTiposInvalidos(t *testing.T) {
	t.Parallel()

	cenariosDeTeste := []cenarioTeste{
		{"Praça da Sé", "Tipo inválido"},
		{"Largo do Machado", "Tipo inválido"},
		{"Viela do Fim", "Tipo inválido"},
	}

	for _, cenario := range cenariosDeTeste {
		tipoEnderecoRecebido := TipoDeEndereco(cenario.enderecoInserido)
		if tipoEnderecoRecebido != cenario.retornoEsperado {
			t.Errorf("Para o endereço '%s', o tipo de endereço esperado era '%s', mas recebeu '%s'", cenario.enderecoInserido, cenario.retornoEsperado, tipoEnderecoRecebido)
		}
	}
}
