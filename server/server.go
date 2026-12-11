package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	// Driver SQLite em Go puro (sem CGO). O underscore import só registra
	// o driver no database/sql, como na aula "Banco de dados › 03".
	_ "modernc.org/sqlite"
)

const (
	urlCotacao     = "https://economia.awesomeapi.com.br/json/last/USD-BRL"
	timeoutAPI     = 200 * time.Millisecond
	timeoutBanco   = 10 * time.Millisecond
	arquivoBanco   = "cotacoes.db"
	enderecoServer = ":8080"
)

// Cotacao espelha o objeto "USDBRL" devolvido pela AwesomeAPI.
type Cotacao struct {
	Code       string `json:"code"`
	Codein     string `json:"codein"`
	Name       string `json:"name"`
	High       string `json:"high"`
	Low        string `json:"low"`
	VarBid     string `json:"varBid"`
	PctChange  string `json:"pctChange"`
	Bid        string `json:"bid"`
	Ask        string `json:"ask"`
	Timestamp  string `json:"timestamp"`
	CreateDate string `json:"create_date"`
}

type respostaAPI struct {
	USDBRL Cotacao `json:"USDBRL"`
}

func main() {
	db, err := sql.Open("sqlite", arquivoBanco)
	if err != nil {
		log.Fatalf("erro ao abrir o banco: %v", err)
	}
	defer db.Close()

	if err := criarTabela(db); err != nil {
		log.Fatalf("erro ao criar a tabela: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/cotacao", cotacaoHandler(db))

	log.Printf("servidor ouvindo em %s (GET /cotacao)", enderecoServer)
	log.Fatal(http.ListenAndServe(enderecoServer, mux))
}

func criarTabela(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS cotacoes (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		code        TEXT NOT NULL,
		codein      TEXT NOT NULL,
		bid         TEXT NOT NULL,
		ask         TEXT,
		timestamp   TEXT,
		create_date TEXT,
		criado_em   DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	return err
}

func cotacaoHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Contexto da própria requisição (aula "Context › 03"): se o client
		// desistir, as chamadas abaixo também são canceladas.
		ctx := r.Context()

		cotacao, err := buscarCotacao(ctx)
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Printf("timeout de %v excedido ao chamar a API de câmbio: %v", timeoutAPI, err)
				http.Error(w, "timeout ao consultar a cotação", http.StatusGatewayTimeout)
				return
			}
			log.Printf("erro ao chamar a API de câmbio: %v", err)
			http.Error(w, "erro ao consultar a cotação", http.StatusBadGateway)
			return
		}

		// Falha ao gravar não impede a resposta: a cotação foi obtida,
		// o erro só fica registrado no console do servidor.
		if err := salvarCotacao(ctx, db, cotacao); err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Printf("timeout de %v excedido ao gravar no banco: %v", timeoutBanco, err)
			} else {
				log.Printf("erro ao gravar no banco: %v", err)
			}
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(cotacao); err != nil {
			log.Printf("erro ao escrever a resposta: %v", err)
		}
	}
}

// buscarCotacao chama a AwesomeAPI com no máximo 200ms
// (aulas "Pacotes importantes › 21" e "Context › 04").
func buscarCotacao(ctx context.Context) (*Cotacao, error) {
	ctx, cancel := context.WithTimeout(ctx, timeoutAPI)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, urlCotacao, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("API de câmbio respondeu " + resp.Status + ": " + string(body))
	}

	var dados respostaAPI
	if err := json.Unmarshal(body, &dados); err != nil {
		return nil, err
	}
	return &dados.USDBRL, nil
}

// salvarCotacao grava a cotação com no máximo 10ms, usando prepared
// statement (aula "Banco de dados › 03") na versão com contexto.
func salvarCotacao(ctx context.Context, db *sql.DB, c *Cotacao) error {
	ctx, cancel := context.WithTimeout(ctx, timeoutBanco)
	defer cancel()

	stmt, err := db.PrepareContext(ctx,
		"INSERT INTO cotacoes (code, codein, bid, ask, timestamp, create_date) VALUES (?, ?, ?, ?, ?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.ExecContext(ctx, c.Code, c.Codein, c.Bid, c.Ask, c.Timestamp, c.CreateDate)
	return err
}
