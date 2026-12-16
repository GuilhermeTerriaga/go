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
	c := cachorro{"nomeDog", "Piquinês", 3}
	fmt.Println(c)
	dogEmJSON, err := json.Marshal(
		c,
	) //Marshal vai pegar a estrutura de dados e transformá-lo num json, também existe unmarshal, que faz exatamente o contrario
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dogEmJSON)
	fmt.Println(bytes.NewBuffer(dogEmJSON))

	c2 := map[string]string{
		"nome":  "rex",
		"raca":  "pipquines2",
		"idade": "900",
	}

	dogEmJSON2, err := json.Marshal(c2)
	fmt.Println(dogEmJSON2)
	fmt.Println(bytes.NewBuffer(dogEmJSON2))

}
