package notify

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Ntfy struct {
	baseURL string
	topic   string
	client  *http.Client
}

func NewNtfy(topic string) *Ntfy {
	return &Ntfy{
		baseURL: "https://ntfy.sh",
		topic:   topic,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (n *Ntfy) Send(title, message, clickURL string) error {
	req, err := http.NewRequest(http.MethodPost, n.baseURL+"/"+n.topic, strings.NewReader(message))
	if err != nil {
		return fmt.Errorf("criando requisição: %w", err)
	}
	req.Header.Set("Title", title)
	if clickURL != "" {
		req.Header.Set("Click", clickURL)
	}

	resp, err := n.client.Do(req)
	if err != nil {
		return fmt.Errorf("enviando push: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ntfy respondeu %s", resp.Status)
	}
	return nil
}
