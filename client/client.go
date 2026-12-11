package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	urlServidor    = "http://localhost:8080/cotacao"
	timeoutServer  = 300 * time.Millisecond
	arquivoCotacao = "cotacao.txt"
)

// O client só precisa do valor atual do câmbio: o campo "bid".
// Os demais campos do JSON são ignorados no Unmarshal.
type cotacao struct {
	Bid string `json:"bid"`
}

func main() {
	// Contexto com timeout do lado do client (aula "Context › 04").
	ctx, cancel := context.WithTimeout(context.Background(), timeoutServer)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, urlServidor, nil)
	if err != nil {
		log.Fatalf("erro ao criar a requisição: %v", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Fatalf("timeout de %v excedido ao aguardar o servidor: %v", timeoutServer, err)
		}
		log.Fatalf("erro ao chamar o servidor: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Fatalf("timeout de %v excedido ao ler a resposta: %v", timeoutServer, err)
		}
		log.Fatalf("erro ao ler a resposta: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		log.Fatalf("servidor respondeu %s: %s", resp.Status, body)
	}

	var c cotacao
	if err := json.Unmarshal(body, &c); err != nil {
		log.Fatalf("erro ao interpretar o JSON: %v", err)
	}

	// Gravação do arquivo (aulas "Pacotes importantes › 01" e "› 05").
	f, err := os.Create(arquivoCotacao)
	if err != nil {
		log.Fatalf("erro ao criar %s: %v", arquivoCotacao, err)
	}
	defer f.Close()

	if _, err := f.WriteString(fmt.Sprintf("Dólar: %s", c.Bid)); err != nil {
		log.Fatalf("erro ao escrever em %s: %v", arquivoCotacao, err)
	}

	log.Printf("cotação salva em %s -> Dólar: %s", arquivoCotacao, c.Bid)
}
