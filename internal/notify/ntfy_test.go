package notify

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Error("metodo Post esperado")
			}

			if r.URL.Path != "/meu-topico" {
				t.Error("URL diferente da esperada")
			}

			if r.Header.Get("Title") != "Meu Título" {
				t.Error("Title diferente do esperado")
			}

			if r.Header.Get("Click") != "Meu Click" {
				t.Error("Click diferente do esperado")
			}

			body, _ := io.ReadAll(r.Body)
			if string(body) != "Meu body" {
				t.Error("Body diferente do esperado")
			}
		},
	))
	defer srv.Close()

	n := &Ntfy{baseURL: srv.URL, topic: "meu-topico", client: srv.Client()}

	err := n.Send("Meu Título", "Meu body", "Meu Click")

	if err != nil {
		t.Fatal(err)
	}
}

func TestSendErro(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
		},
	))
	defer srv.Close()

	n := &Ntfy{baseURL: srv.URL, topic: "meu-topico", client: srv.Client()}

	err := n.Send("Meu Título", "Meu body", "Meu Click")

	if err == nil {
		t.Fatal("Era esperado um erro")
	}
}
