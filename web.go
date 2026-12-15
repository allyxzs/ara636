package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Servidor do telefone de baquelite: só 127.0.0.1, corpo limitado,
// sem log de acesso, nenhuma rede externa. A API recebe a
// transcrição no corpo e devolve o registro — nada é gravado.

const maxCorpo = 1 << 20 // 1 MiB

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/health", apiHealth)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/registrar", apiRegistrar)
	return cabecalhosSeguros(mux)
}

func cabecalhosSeguros(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		proximo.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Printf("ARA 636 — telefone de baquelite na linha em http://127.0.0.1:%d (só nesta máquina; Ctrl+C desliga)\n", porta)
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]any{"ok": false, "erro": msg})
}

func metodo(w http.ResponseWriter, r *http.Request, permitido string) bool {
	if r.Method == permitido {
		return true
	}
	w.Header().Set("Allow", permitido)
	erroJSON(w, http.StatusMethodNotAllowed, "use "+permitido+" nesta rota")
	return false
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "número não encontrado nesta central")
		return
	}
	if !metodo(w, r, http.MethodGet) {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaHTML()))
}

func apiHealth(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodGet) {
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"ok": true, "agente": "ara636", "porta": 6360,
		"nome": "Ponte de Voz", "versao": versao, "rede_externa": false,
	})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodGet) {
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"ok": true, "ligacao": ligacaoDemo(), "registro": registroDemo(),
	})
}

// apiRegistrar aceita a ligação em JSON direto, ou {"texto": "..."}
// com a transcrição no formato texto.
func apiRegistrar(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodPost) {
		return
	}
	dados, err := io.ReadAll(io.LimitReader(r.Body, maxCorpo+1))
	if err != nil || len(dados) > maxCorpo {
		erroJSON(w, http.StatusBadRequest, "corpo inválido ou maior que 1 MiB")
		return
	}
	var envelope struct {
		Texto *string `json:"texto"`
	}
	var lig Ligacao
	if json.Unmarshal(dados, &envelope) == nil && envelope.Texto != nil {
		lig, err = lerLigacaoTexto(*envelope.Texto)
	} else {
		lig, err = lerLigacao(dados)
	}
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	registro, err := analisar(lig)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"ok": true, "registro": registro,
		"relatorio": strings.TrimSpace(relatorioTexto(registro)),
	})
}
