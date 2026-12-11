# Desafio Client-Server API (Full Cycle · Go Expert)

Dois programas em Go que trocam a cotação do dólar respeitando limites de tempo com o pacote `context`:

- **server** (`server/server.go`): expõe `GET /cotacao` na porta 8080, consulta a [AwesomeAPI](https://economia.awesomeapi.com.br/json/last/USD-BRL), grava cada cotação no SQLite e devolve o JSON ao client.
- **client** (`client/client.go`): pede a cotação ao server, pega só o campo `bid` e grava em `cotacao.txt` no formato `Dólar: {valor}`.

## Limites de tempo

| Onde | Limite | Se estourar |
| --- | --- | --- |
| Server chamando a API de câmbio | 200 ms | loga o erro e responde `504` ao client |
| Server gravando no SQLite | 10 ms | loga o erro; a cotação ainda é devolvida ao client |
| Client esperando o server | 300 ms | loga o erro e encerra |

Todos os limites usam `context.WithTimeout`. O server parte de `r.Context()`, então, se o client desistir, a chamada à API e a gravação no banco também são canceladas.

## Requisitos

- Go 1.24 ou mais novo
- Não precisa de CGO nem de SQLite instalado: o driver `modernc.org/sqlite` é escrito em Go.

## Como rodar

Em um terminal, na raiz do projeto, suba o server:

```bash
go run ./server
```

Ele cria o arquivo `cotacoes.db` na pasta em que foi iniciado e fica ouvindo em `http://localhost:8080/cotacao`.

Em outro terminal, também na raiz, rode o client:

```bash
go run ./client
```

O client cria (ou sobrescreve) `cotacao.txt` na pasta em que foi executado:

```
Dólar: 5.7463
```

Para ver o JSON completo devolvido pelo server:

```bash
curl http://localhost:8080/cotacao
```

Para conferir as cotações gravadas (se tiver o `sqlite3` instalado):

```bash
sqlite3 cotacoes.db "SELECT id, bid, criado_em FROM cotacoes;"
```

## Observação sobre os 200 ms

A primeira chamada depois de subir o server precisa resolver o DNS e abrir a conexão TLS com a AwesomeAPI, e às vezes isso sozinho passa de 200 ms. Nesse caso o server loga `context deadline exceeded` e o client recebe `504`. Esse é o comportamento esperado pelo desafio. As chamadas seguintes reaproveitam a conexão e costumam caber no limite.
