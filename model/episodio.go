package model

import (
	"fmt"
	"strconv"
	"time"
)

type Episodio struct {
	Temporada      int
	Titulo         string
	NumeroEpisodio int
	Avaliacao      float64
	DataLancamento *time.Time // ponteiro porque pode ser nil (equivalente ao null do Java)
}

func NewEpisodio(numeroTemporada int, dados DadosEpisodio) Episodio {
	ep := Episodio{
		Temporada: numeroTemporada,
		Titulo:    dados.Titulo,
	}

	// equivalente ao try/catch NumberFormatException
	numero, err := strconv.Atoi(dados.Numero)
	ep.NumeroEpisodio = numero
	if err != nil {
		ep.NumeroEpisodio = 0
	}

	// equivalente ao try/catch NumberFormatException na avaliação
	avaliacao, err := strconv.ParseFloat(dados.Avaliacao, 64)
	if err != nil {
		ep.Avaliacao = 0.0
	} else {
		ep.Avaliacao = avaliacao
	}

	// equivalente ao try/catch DateTimeParseException
	// OMDB usa formato "YYYY-MM-DD"
	t, err := time.Parse("2006-01-02", dados.DataLancamento)
	if err != nil {
		ep.DataLancamento = nil
	} else {
		ep.DataLancamento = &t
	}

	return ep
}

func (e Episodio) String() string {
	data := "N/A"
	if e.DataLancamento != nil {
		data = e.DataLancamento.Format("2006-01-02")
	}
	return fmt.Sprintf(
		"temporada=%d, titulo='%s', numeroEpisodio=%d, avaliacao=%.1f, dataLancamento=%s",
		e.Temporada, e.Titulo, e.NumeroEpisodio, e.Avaliacao, data,
	)
}
