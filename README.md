# goexpert-desafio-multihreading

Este projeto é uma solução para o desafio técnico de Multithreading da Pós Go Expert (Full Cycle).

## Como utilizar

- Para rodar o programa execute:
  ```
  go run main.go <cep desejado sem hífen>
  ```

  Exemplo: 
  ```
  go run main.go 01451001
  ```

  Exemplo de retorno:
  ```
  API Name: Brasil API
  Response: {"cep":"01451001","state":"SP","city":"São Paulo","neighborhood":"Jardim Paulistano","street":"Avenida Brigadeiro Faria Lima","service":"open-cep"}
  ```

## Requisitos

- Go 1.18 ou superior instalado.