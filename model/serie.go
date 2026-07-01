package model

type DadosSerie struct {
	Titulo          string `json:"Title"`
	TotalTemporadas int    `json:"totalSeasons,string"` // OMDB retorna string, não int
	Avaliacao       string `json:"imdbRating"`
	Genero          string `json:"Genre"`
	Atores          string `json:"Actors"`
	Poster          string `json:"Poster"`
	Sinopse         string `json:"Plot"`
}

type DadosTemporada struct {
	Numero    int             `json:"Season,string"`
	Episodios []DadosEpisodio `json:"Episodes"`
}

type DadosEpisodio struct {
	Titulo         string `json:"Title"`
	Numero         string `json:"Episode"`
	Avaliacao      string `json:"imdbRating"`
	DataLancamento string `json:"Released"`
}
