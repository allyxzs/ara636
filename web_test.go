package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 {
		t.Fatalf("health status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara636" || corpo["porta"] != float64(6360) {
		t.Fatalf("health fora do padrão: %v", corpo)
	}
}

func TestPaginaBaquelite(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 {
		t.Fatalf("página status %d", rec.Code)
	}
	html := rec.Body.String()
	for _, marca := range []string{"baquelite", "Fichário rotativo", "disco", "Consentimento: sim"} {
		if !strings.Contains(html, marca) {
			t.Fatalf("página sem %q", marca)
		}
	}
	if strings.Contains(html, "http://") && !strings.Contains(html, "127.0.0.1") {
		t.Fatal("página referencia recurso externo")
	}
}

func TestAPIDemoERegistrar(t *testing.T) {
	mux := novoMux()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Marina Duarte") {
		t.Fatalf("demo da API falhou: %d %s", rec.Code, rec.Body.String())
	}

	corpo := `{"texto":"Contato: Rui\nData: 2026-12-15\nConsentimento: sim\nRui: Ficou ótimo, obrigado.\nVocê: Vou enviar a proposta amanhã."}`
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/registrar", strings.NewReader(corpo))
	mux.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("registrar status %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "2026-12-16") {
		t.Fatalf("prazo amanhã não calculado: %s", rec.Body.String())
	}
}

func TestAPISemConsentimentoRecusa(t *testing.T) {
	corpo := `{"contato":{"nome":"Rui"},"data":"2026-12-15","consentimento":false,"falas":[{"falante":"Rui","texto":"Oi, tudo bem por aí."}]}`
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("POST", "/api/registrar", strings.NewReader(corpo)))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "consentimento") {
		t.Fatalf("esperava 400 de consentimento, veio %d %s", rec.Code, rec.Body.String())
	}
}

func TestMetodoERotaErrados(t *testing.T) {
	mux := novoMux()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/health", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST health devia ser 405, veio %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/nada", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida devia ser 404, veio %d", rec.Code)
	}
}
