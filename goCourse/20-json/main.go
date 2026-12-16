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
	dogEmJSON, err := json.Marshal(c)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dogEmJSON)
	fmt.Println(bytes.NewBuffer(dogEmJSON))

}
