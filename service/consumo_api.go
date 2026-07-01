package service

import (
	"fmt"
	"io"
	"net/http"
)

type ConsumoApi struct{}

func (c *ConsumoApi) ObterDados(endereco string) string {
	resp, err := http.Get(endereco)
	if err != nil {
		panic(fmt.Sprintf("erro ao fazer requisição: %v", err))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(fmt.Sprintf("erro ao ler resposta: %v", err))
	}

	return string(body)
}