package service

import (
	"encoding/json"
	"fmt"
)

// IConverteDados é a interface equivalente à Java
type IConverteDados interface {
	ObterDados(jsonStr string, dest interface{})
}

type ConverteDados struct{}

// dest deve ser um ponteiro para a struct destino (ex: &model.DadosSerie{})
func (c *ConverteDados) ObterDados(jsonStr string, dest interface{}) {
	if err := json.Unmarshal([]byte(jsonStr), dest); err != nil {
		panic(fmt.Sprintf("erro ao converter JSON: %v", err))
	}
}