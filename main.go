package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

type BrasilAPIResponse struct {
	Cep          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
	Service      string `json:"service"`
}

type ViaCEPResponse struct {
	Cep         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	Uf          string `json:"uf"`
	Ibge        string `json:"ibge"`
	Gia         string `json:"gia"`
	Ddd         string `json:"ddd"`
	Siafi       string `json:"siafi"`
}

type Result struct {
	API     string
	Address interface{}
}

func fetchBrasilAPI(cep string, ch chan<- Result) {
	url := fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%s", cep)
	resp, err := http.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	var data BrasilAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return
	}
	ch <- Result{API: "BrasilAPI", Address: data}
}

func fetchViaCEP(cep string, ch chan<- Result) {
	url := fmt.Sprintf("http://viacep.com.br/ws/%s/json/", cep)
	resp, err := http.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	var data ViaCEPResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return
	}
	ch <- Result{API: "ViaCEP", Address: data}
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Uso: multithreading <CEP>\nExemplo: multithreading 01153000")
	}

	cep := os.Args[1]

	chBrasil := make(chan Result, 1)
	chViaCEP := make(chan Result, 1)

	go fetchBrasilAPI(cep, chBrasil)
	go fetchViaCEP(cep, chViaCEP)

	select {
	case result := <-chBrasil:
		fmt.Printf("API mais rapida: %s\n\n", result.API)
		printResult(result.Address)
	case result := <-chViaCEP:
		fmt.Printf("API mais rapida: %s\n\n", result.API)
		printResult(result.Address)
	case <-time.After(1 * time.Second):
		log.Fatal("Erro: timeout - nenhuma API respondeu em 1 segundo")
	}
}

func printResult(address interface{}) {
	data, err := json.MarshalIndent(address, "", "  ")
	if err != nil {
		log.Printf("Erro ao formatar resultado: %v", err)
		return
	}
	fmt.Println("Endereco:")
	fmt.Println(string(data))
}
