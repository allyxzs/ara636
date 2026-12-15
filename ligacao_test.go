package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestDemoDeterministica(t *testing.T) {
	if rodarDemo() != rodarDemo() {
		t.Fatal("demo não é determinística")
	}
	r := registroDemo()
	if r.Contato.Nome != "Marina Duarte" || r.Data != "2026-12-15" {
		t.Fatalf("demo inesperada: %+v", r.Contato)
	}
	if len(r.Compromissos) == 0 {
		t.Fatal("demo sem compromissos")
	}
}

func TestConsentimentoObrigatorio(t *testing.T) {
	lig := ligacaoDemo()
	lig.Consentimento = false
	if _, err := analisar(lig); err == nil || !strings.Contains(err.Error(), "consentimento") {
		t.Fatalf("esperava recusa por consentimento, veio %v", err)
	}
}

func TestValidacoes(t *testing.T) {
	lig := ligacaoDemo()
	lig.Contato.Nome = ""
	if _, err := analisar(lig); err == nil {
		t.Fatal("contato sem nome devia falhar")
	}
	lig = ligacaoDemo()
	lig.Falas = nil
	if _, err := analisar(lig); err == nil {
		t.Fatal("sem falas devia falhar")
	}
	lig = ligacaoDemo()
	lig.Data = "15/12/2026"
	if _, err := analisar(lig); err == nil {
		t.Fatal("data fora do formato devia falhar")
	}
}

func TestExtrairPrazo(t *testing.T) {
	base := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC) // terça
	casos := map[string]string{
		"envio amanhã cedo":         "2026-12-16",
		"confirmo até sexta":        "2026-12-18",
		"te ligo em 2 dias":         "2026-12-17",
		"visita para o dia 22":      "2026-12-22",
		"vencimento 20/12":          "2026-12-20",
		"semana que vem a gente vê": "2026-12-22",
		"sem prazo nenhum aqui":     "",
		"até terça que vem":         "2026-12-22",
	}
	for frase, esperado := range casos {
		if got := extrairPrazo(frase, base); got != esperado {
			t.Errorf("extrairPrazo(%q) = %q, queria %q", frase, got, esperado)
		}
	}
}

func TestSentimentoLexicoENegacao(t *testing.T) {
	lig := ligacaoDemo()
	lig.Falas = []Fala{
		{Falante: "Cliente", Texto: "O serviço ficou ótimo, estou satisfeito e recomendo."},
		{Falante: "Você", Texto: "Que problema terrível, houve atraso e erro."}, // atendente não conta
	}
	s := analisarSentimento(lig)
	if s.Rotulo != "positivo" || s.Negativos != 0 {
		t.Fatalf("sentimento inesperado: %+v", s)
	}
	lig.Falas = []Fala{{Falante: "Cliente", Texto: "Não gostei, houve atraso, erro e muita frustração. Estou insatisfeito."}}
	s = analisarSentimento(lig)
	if s.Rotulo != "negativo" {
		t.Fatalf("negação devia virar o jogo: %+v", s)
	}
}

func TestCompromissosEAcoes(t *testing.T) {
	r := registroDemo()
	achouContrato := false
	for _, c := range r.Compromissos {
		if strings.Contains(c.OQue, "contrato") && c.Prazo == "2026-12-16" {
			achouContrato = true
		}
	}
	if !achouContrato {
		t.Fatalf("compromisso do contrato (amanhã=2026-12-16) não achado: %+v", r.Compromissos)
	}
	achouBoleto := false
	for _, a := range r.ItensDeAcao {
		if strings.Contains(a.OQue, "boleto") && a.Responsavel == "Você" {
			achouBoleto = true
		}
	}
	if !achouBoleto {
		t.Fatalf("pedido do boleto devia ser ação sua: %+v", r.ItensDeAcao)
	}
	if r.FollowUp.Data != "2026-12-16" {
		t.Fatalf("follow-up devia ser o prazo mais próximo (2026-12-16), veio %s", r.FollowUp.Data)
	}
}

func TestMascaras(t *testing.T) {
	if got := mascararTelefone("+55 11 98765-4321"); got != "••••4321" {
		t.Fatalf("telefone mascarado = %q", got)
	}
	lig := ligacaoDemo()
	lig.Falas = append(lig.Falas, Fala{Falante: "Marina", Texto: "O token: abcdef123456 ficou anotado na proposta."})
	r, err := analisar(lig)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(r.Resumo, "abcdef123456") {
		t.Fatalf("segredo vazou no resumo: %s", r.Resumo)
	}
	if strings.Contains(relatorioTexto(r), "98765") {
		t.Fatal("telefone inteiro vazou no relatório")
	}
}

func TestLerTextoEJSONEquivalentes(t *testing.T) {
	jsonBytes, err := os.ReadFile("exemplo/ligacao-exemplo.json")
	if err != nil {
		t.Fatal(err)
	}
	txtBytes, err := os.ReadFile("exemplo/transcricao-exemplo.txt")
	if err != nil {
		t.Fatal(err)
	}
	ligJSON, err := lerLigacao(jsonBytes)
	if err != nil {
		t.Fatal(err)
	}
	ligTxt, err := lerLigacao(txtBytes)
	if err != nil {
		t.Fatal(err)
	}
	if len(ligJSON.Falas) != len(ligTxt.Falas) || ligTxt.Contato.Nome != "Marina Duarte" || !ligTxt.Consentimento {
		t.Fatalf("formatos divergem: json %d falas, txt %d falas, consentimento %v",
			len(ligJSON.Falas), len(ligTxt.Falas), ligTxt.Consentimento)
	}
	if ligTxt.Falas[3].TempoSeg != 75 {
		t.Fatalf("tempo [01:15] devia ser 75s, veio %d", ligTxt.Falas[3].TempoSeg)
	}
	rj, err := analisar(ligJSON)
	if err != nil {
		t.Fatal(err)
	}
	rt, err := analisar(ligTxt)
	if err != nil {
		t.Fatal(err)
	}
	if relatorioTexto(rj) != relatorioTexto(rt) {
		t.Fatal("registro do JSON e do texto deviam ser idênticos")
	}
}

func TestTextoInvalido(t *testing.T) {
	if _, err := lerLigacaoTexto("linha solta sem dois pontos nem cabecalho"); err == nil {
		t.Fatal("linha irreconhecível devia falhar")
	}
	if _, err := lerLigacaoJSON([]byte(`{"campo_inventado": 1}`)); err == nil {
		t.Fatal("campo desconhecido devia falhar")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := graficoSVG(), graficoSVG()
	if a != b {
		t.Fatal("grafico não determinístico")
	}
	if !strings.HasPrefix(a, "<svg") || !strings.Contains(a, "Marina Duarte") {
		t.Fatal("grafico sem cara de gráfico da demo")
	}
	arquivo, err := os.ReadFile("assets/grafico.svg")
	if err != nil {
		t.Fatal(err)
	}
	if string(arquivo) != a {
		t.Fatal("assets/grafico.svg difere do comando grafico")
	}
}

func TestResumoExtrativo(t *testing.T) {
	r := registroDemo()
	// Toda frase do resumo existe na transcrição (nada inventado).
	transcricao := ""
	for _, f := range ligacaoDemo().Falas {
		transcricao += " " + f.Texto
	}
	for _, frase := range frasesDe(r.Resumo) {
		if !strings.Contains(transcricao, frase) {
			t.Fatalf("frase do resumo não está na transcrição: %q", frase)
		}
	}
}
