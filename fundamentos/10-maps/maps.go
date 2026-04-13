package main

import "fmt"

func main() {
	fmt.Println("Maps")

	usuario := map[string]string{
		"nome":      "Predo",
		"sobrenome": "Silva",
	}

	fmt.Println(usuario["nome"])

	delete(usuario, "nome")
	fmt.Println(usuario)

	usuario["signo"] = "Sagitário"

	fmt.Println(usuario)
}
