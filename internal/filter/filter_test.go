package filter

import "testing"

func TestMatch(t *testing.T) {
	f, err := New([]string{"PETR", "PRIO", "CPTS", "RBR"})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		headline string
		wantCode string
		wantOK   bool
	}{
		{"ação com segmento", "PETROBRAS (PETR-N2) - Fato Relevante", "PETR", true},
		{"só o código", "PETRORIO (PRIO) - Comunicado ao Mercado", "PRIO", true},
		{"fundo com 11", "CAPITANIA SEC (CPTS11) - Rendimentos", "CPTS", true},
		{"minúsculas", "petrobras (petr-n2) - aviso", "PETR", true},
		{"palavra parecida fora do parêntese", "XPTO (ABCD) - PRIORIDADE NA OFERTA", "", false},
		{"prefixo de outro código", "OPEA (RBRA) CRI E:241 S:1", "", false},
		{"empresa não acompanhada", "BANCO BMG (BMGB-N1) - Mapa", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, ok := f.Match(tt.headline)
			if code != tt.wantCode || ok != tt.wantOK {
				t.Errorf("Match(%q) = (%q, %v); quero (%q, %v)", tt.headline, code, ok, tt.wantCode, tt.wantOK)
			}
		})
	}
}

func TestNewListaVazia(t *testing.T) {
	if _, err := New(nil); err == nil {
		t.Error("esperava erro com lista vazia")
	}
}
