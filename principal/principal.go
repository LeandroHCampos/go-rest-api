package principal

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/LeandroHCampos/go-rest-api/model"
	"github.com/LeandroHCampos/go-rest-api/service"
)

const (
	endereco = "https://www.omdbapi.com/?t="
	apiKey   = "&apikey=6585022c"
)

type Principal struct {
	leitura    *bufio.Reader
	consumo    service.ConsumoApi
	conversor  service.ConverteDados
	dadosSerie []model.DadosSerie
}

func New() *Principal {
	return &Principal{
		leitura: bufio.NewReader(os.Stdin),
	}
}

func (p *Principal) ExibeMenu() {
	opcao := -1
	for opcao != 0 {

		menu := `
1 - Buscar séries
2 - Buscar episódios
3 - Listar séries buscadas

0 - Sair
`
		fmt.Println(menu)

		fmt.Scan(&opcao)
		p.leitura.ReadString('\n') // limpa o buffer, equivalente ao nextLine() após nextInt()

		switch opcao {
		case 1:
			p.buscarSerieWeb()
		case 2:
			p.buscarEpisodioPorSerie()
		case 3:
			p.listarSeriesBuscadas()
		case 0:
			fmt.Println("Saindo...")
		default:
			fmt.Println("Opção inválida")
		}
	}
}

func (p *Principal) buscarSerieWeb() {
	dados := p.getDadosSerie()
	p.dadosSerie = append(p.dadosSerie, dados)
	fmt.Printf("%+v\n", dados)
}

func (p *Principal) getDadosSerie() model.DadosSerie {
	fmt.Println("Digite o nome da série para busca")

	entrada, _ := p.leitura.ReadString('\n')
	nomeSerie := strings.TrimSpace(entrada)

	url := endereco + strings.ReplaceAll(nomeSerie, " ", "+") + apiKey
	json := p.consumo.ObterDados(url)

	var dados model.DadosSerie
	p.conversor.ObterDados(json, &dados)

	return dados
}

func (p *Principal) buscarEpisodioPorSerie() {
	dadosSerie := p.getDadosSerie()
	var temporadas []model.DadosTemporada

	for i := 1; i <= dadosSerie.TotalTemporadas; i++ {
		url := endereco +
			strings.ReplaceAll(dadosSerie.Titulo, " ", "+") +
			fmt.Sprintf("&season=%d", i) +
			apiKey

		json := p.consumo.ObterDados(url)

		var dadosTemporada model.DadosTemporada
		p.conversor.ObterDados(json, &dadosTemporada)

		temporadas = append(temporadas, dadosTemporada)
	}

	for _, t := range temporadas {
		fmt.Printf("%+v\n", t)
	}
}

func (p *Principal)listarSeriesBuscadas() {
	for _, serie := range p.dadosSerie {
		fmt.Printf("%+v\n", serie)
	}
}
