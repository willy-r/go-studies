package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
)

type cachorro struct {
	Nome  string `json:"nome"`
	Raca  string `json:"raca"`
	Idade uint   `json:"idade"`
}

func main() {
	c := cachorro{"Rex", "Dálmata", 3}
	fmt.Println(c)

	cEmJson, err := json.Marshal(c)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(cEmJson)
	fmt.Println(bytes.NewBuffer(cEmJson))

	c2 := map[string]string{
		"nome": "Toby",
		"raca": "Poodle",
	}

	c2EmJson, err := json.Marshal(c2)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(c2EmJson)
	fmt.Println(bytes.NewBuffer(c2EmJson))
}
