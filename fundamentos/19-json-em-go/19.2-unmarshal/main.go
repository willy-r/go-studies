package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type cachorro struct {
	Nome  string `json:"-"`
	Raca  string `json:"raca"`
	Idade uint   `json:"idade"`
}

func main() {
	cEmJson := `{"nome":"Rex","raca":"Dálmata","idade":3}`
	var c cachorro

	if err := json.Unmarshal([]byte(cEmJson), &c); err != nil {
		log.Fatal(err)
	}
	fmt.Println(c)

	cEmJson2 := `{"nome":"Toby","raca":"Poodle"}`
	c2 := make(map[string]string)

	if err := json.Unmarshal([]byte(cEmJson2), &c2); err != nil {
		log.Fatal(err)
	}
	fmt.Println(c2)
}
