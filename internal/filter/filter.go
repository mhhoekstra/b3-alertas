package filter

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type Filter struct {
	re *regexp.Regexp
}

func New(codes []string) (*Filter, error) {
	if len(codes) == 0 {
		return nil, errors.New("lista de empresas vazia")
	}

	parts := make([]string, len(codes))
	for i, c := range codes {
		c = strings.ToUpper(strings.TrimSpace(c))
		if c == "" {
			return nil, fmt.Errorf("código vazio na posição %d", i)
		}
		parts[i] = regexp.QuoteMeta(c)
	}

	pattern := `\((` + strings.Join(parts, "|") + `)\d{0,2}(-[A-Z0-9]+)?\)`
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("regex inválida: %w", err)
	}
	return &Filter{re: re}, nil
}

func (f *Filter) Match(headline string) (string, bool) {
	m := f.re.FindStringSubmatch(strings.ToUpper(headline))
	if m == nil {
		return "", false
	}
	return m[1], true
}
