package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

type ResponseData struct {
	APIName  string
	Response string
}

func main() {
	args := os.Args
	if len(args) == 1 {
		log.Fatal("Erro: informe o CEP para continuar. Exemplo de entrada válida: 01451001")
	}

	cep := os.Args[1]
	if !isValidCEP(cep) {
		log.Fatal("Erro: formato de CEP inválido. Exemplo de entrada válida: 01451001")
	}

	brapiChan := make(chan string)
	viacepChan := make(chan string)
	go DoRequest(fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%s", cep), brapiChan)
	go DoRequest(fmt.Sprintf("http://viacep.com.br/ws/%s/json", cep), viacepChan)

	select {
	case viacepResult := <-viacepChan:
		responseData := ResponseData{APIName: "Via CEP", Response: viacepResult}
		fmt.Println(responseData)
	case brapiResult := <-brapiChan:
		responseData := ResponseData{APIName: "Brasil API", Response: brapiResult}
		fmt.Println(responseData)
	case <-time.After(1 * time.Second):
		fmt.Println("Timeout")
	}
}

func DoRequest(url string, response chan string) {
	client := http.Client{}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		panic(err)
	}

	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()

	result, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	response <- string(result)
}

func isValidCEP(cep string) bool {
	cep = strings.ReplaceAll(cep, "-", "")
	re := regexp.MustCompile(`^\d{8}$`)

	return re.MatchString(cep)
}

func (r ResponseData) String() string {
	return fmt.Sprintf("API Name: %s\nResponse: %s\n", r.APIName, r.Response)
}
