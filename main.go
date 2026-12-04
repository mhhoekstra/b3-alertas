package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	_ "time/tzdata"
)

const baseURL = "https://sistemasweb.b3.com.br/PlantaoNoticias/Noticias/ListarTitulosNoticias"

type newsWrapper struct {
	NwsMsg News `json:"NwsMsg"`
}

type News struct {
	ID       int64  `json:"id"`
	AgencyID int    `json:"IdAgencia"`
	DateTime string `json:"dateTime"`
	Headline string `json:"headline"`
}

func fetchNews(day time.Time) ([]News, error) {
	q := url.Values{}
	q.Set("agencia", "18")
	q.Set("palavra", "")
	q.Set("dataInicial", day.Format("2006-01-02"))
	q.Set("dataFinal", day.Format("2006-01-02"))

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(baseURL + "?" + q.Encode())
	if err != nil {
		return nil, fmt.Errorf("requisição falhou: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status inesperado: %s", resp.Status)
	}

	var wrapped []newsWrapper
	if err := json.NewDecoder(resp.Body).Decode(&wrapped); err != nil {
		return nil, fmt.Errorf("JSON inválido: %w", err)
	}

	news := make([]News, 0, len(wrapped))
	for _, w := range wrapped {
		n := w.NwsMsg
		n.Headline = strings.TrimSpace(n.Headline)
		news = append(news, n)
	}
	return news, nil
}

func main() {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro carregando fuso:", err)
		os.Exit(1)
	}
	today := time.Now().In(loc)

	news, err := fetchNews(today)

	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}

	fmt.Printf("%d notícias em %s\n\n", len(news), today.Format("02/01/2006"))
	for _, n := range news {
		fmt.Printf("[%d] %s | %s\n", n.ID, n.DateTime, n.Headline)
	}
}
