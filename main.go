package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/mhhoekstra/b3-alertas/internal/filter"
	"github.com/mhhoekstra/b3-alertas/internal/notify"
	"github.com/mhhoekstra/b3-alertas/internal/store"
)

const baseURL = "https://sistemasweb.b3.com.br/PlantaoNoticias/Noticias/ListarTitulosNoticias"

const defaultCodes = "PETR,PRIO,BRAV,RECV,JHSF,BBDC,PINE,CPTS,CPTI,KIVO,VCRI,BCRI,BGIP,WIZC,CACR,URPR,IBCR"

type newsWrapper struct {
	NwsMsg News `json:"NwsMsg"`
}

type News struct {
	ID       int64  `json:"id"`
	AgencyID int    `json:"IdAgencia"`
	DateTime string `json:"dateTime"`
	Headline string `json:"headline"`
}

func newsURL(n News) string {
	q := url.Values{}
	q.Set("idNoticia", strconv.FormatInt(n.ID, 10))
	q.Set("agencia", strconv.Itoa(n.AgencyID))
	q.Set("dataNoticia", n.DateTime)
	return "https://sistemasweb.b3.com.br/PlantaoNoticias/Noticias/Detail?" + strings.ReplaceAll(q.Encode(), "+", "%20")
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

	dateArg := flag.String("date", "", "use this date instead of the current day")
	dbPath := flag.String("db", "b3-alertas.db", "caminho do banco SQLite")
	codesArg := flag.String("codes", os.Getenv("B3_CODES"), "códigos separados por vírgula")
	flag.Parse()

	rawCodes := *codesArg
	if rawCodes == "" {
		rawCodes = defaultCodes
	}
	codes := strings.Split(rawCodes, ",")

	var effectiveDate time.Time = time.Now().In(loc)

	if *dateArg != "" {
		t, err := time.ParseInLocation("2006-01-02", *dateArg, loc)
		if err != nil {
			fmt.Fprintf(os.Stderr, "erro: %v\n", err)
			os.Exit(1)
		}
		effectiveDate = t
	}

	news, err := fetchNews(effectiveDate)

	if err != nil {
		fmt.Fprintf(os.Stderr, "erro: %v\n", err)
		os.Exit(1)
	}

	flt, err := filter.New(codes)

	if err != nil {
		fmt.Fprintln(os.Stderr, "erro no filtro:", err)
		os.Exit(1)
	}

	topic := os.Getenv("NTFY_TOPIC")

	if topic == "" {
		fmt.Fprintln(os.Stderr, "defina NTFY_TOPIC")
		os.Exit(1)
	}

	st, err := store.New(*dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro: %v\n", err)
		os.Exit(1)
	}
	defer st.Close()

	notifier := notify.NewNtfy(topic)

	fmt.Printf("%d notícias em %s\n\n", len(news), effectiveDate.Format("02/01/2006"))

	for _, n := range news {
		if code, ok := flt.Match(n.Headline); ok {
			sent, err := st.Exists(n.ID)

			if err != nil {
				fmt.Fprintf(os.Stderr, "erro: %v\n", err)
				continue
			}

			if sent {
				continue
			}

			if err := notifier.Send(code, n.Headline, newsURL(n)); err != nil {
				fmt.Fprintln(os.Stderr, "erro no push:", err)
				continue
			}

			err = st.MarkSent(n.ID, code, n.Headline, n.DateTime)

			if err != nil {
				fmt.Fprintf(os.Stderr, "erro: %v\n", err)
				continue
			}

			fmt.Printf("✅ [%s] %s | %s\n", code, n.DateTime, n.Headline)
		}
	}
}
