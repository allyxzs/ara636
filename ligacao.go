package main

// Núcleo do ARA 636 · Ponte de Voz.
//
// Entrada: a TRANSCRIÇÃO local de uma ligação (JSON ou texto com
// metadados), já feita por você ou pela sua ferramenta. Este agente
// NÃO grava, NÃO transcreve áudio e NÃO liga para ninguém — ele lê a
// transcrição que já existe na sua máquina e a transforma num
// registro de CRM: contato, resumo extrativo, sentimento por léxico,
// compromissos, itens de ação, próximos passos e follow-up.
//
// Consentimento: ligação só é processada com `consentimento: true`
// declarado na entrada. Sem isso, o agente recusa — gravar e
// transcrever conversa alheia sem consentimento é problema seu e de
// quem foi gravado; a ponte não ajuda a fingir que não.

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type Contato struct {
	Nome     string `json:"nome"`
	Empresa  string `json:"empresa,omitempty"`
	Telefone string `json:"telefone,omitempty"`
	Email    string `json:"email,omitempty"`
}

type Fala struct {
	Falante  string `json:"falante"`
	Texto    string `json:"texto"`
	TempoSeg int    `json:"tempo_seg,omitempty"`
}

type Ligacao struct {
	Contato       Contato `json:"contato"`
	Data          string  `json:"data"` // AAAA-MM-DD
	DuracaoSeg    int     `json:"duracao_seg,omitempty"`
	Canal         string  `json:"canal,omitempty"`
	Consentimento bool    `json:"consentimento"`
	Falas         []Fala  `json:"falas"`
}

type Compromisso struct {
	Quem   string `json:"quem"`
	OQue   string `json:"o_que"`
	Prazo  string `json:"prazo,omitempty"` // AAAA-MM-DD, quando dá para calcular
	Trecho string `json:"trecho"`
}

type ItemAcao struct {
	Responsavel string `json:"responsavel"`
	OQue        string `json:"o_que"`
	Prazo       string `json:"prazo,omitempty"`
	Trecho      string `json:"trecho"`
}

type Sentimento struct {
	Rotulo     string   `json:"rotulo"` // positivo | neutro | negativo
	Pontuacao  int      `json:"pontuacao"`
	Positivos  int      `json:"positivos"`
	Negativos  int      `json:"negativos"`
	Termos     []string `json:"termos"`
	Explicacao string   `json:"explicacao"`
}

type FollowUp struct {
	Data   string `json:"data"`
	Motivo string `json:"motivo"`
}

type Estatisticas struct {
	Falas           int            `json:"falas"`
	Palavras        int            `json:"palavras"`
	PalavrasPorQuem map[string]int `json:"palavras_por_quem"`
}

type RegistroCRM struct {
	Contato        Contato       `json:"contato"`
	Data           string        `json:"data"`
	DuracaoSeg     int           `json:"duracao_seg,omitempty"`
	Canal          string        `json:"canal,omitempty"`
	Resumo         string        `json:"resumo"`
	Topicos        []string      `json:"topicos"`
	Sentimento     Sentimento    `json:"sentimento"`
	Compromissos   []Compromisso `json:"compromissos"`
	ItensDeAcao    []ItemAcao    `json:"itens_de_acao"`
	ProximosPassos []string      `json:"proximos_passos"`
	FollowUp       FollowUp      `json:"follow_up"`
	Alertas        []string      `json:"alertas"`
	Estatisticas   Estatisticas  `json:"estatisticas"`
	Origem         string        `json:"origem"`
}

// ---------- normalização ----------

var acentos = map[rune]rune{
	'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a',
	'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
	'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i',
	'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o',
	'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u',
	'ç': 'c', 'ñ': 'n',
}

func normalizar(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if sem, ok := acentos[r]; ok {
			r = sem
		}
		b.WriteRune(r)
	}
	return b.String()
}

func palavrasDe(s string) []string {
	return strings.FieldsFunc(normalizar(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// mascararSegredos esconde token/senha/chave citados na conversa:
// o registro de CRM não é lugar de segredo colado em transcrição.
var reSegredo = regexp.MustCompile(`(?i)\b(token|senha|chave[_ ]?api|api[_ ]?key|segredo)\b(\s*[:=]\s*|\s+)(\S+)`)

func mascararSegredos(s string) string {
	return reSegredo.ReplaceAllStringFunc(s, func(m string) string {
		partes := reSegredo.FindStringSubmatch(m)
		valor := partes[3]
		ultimos := valor
		if len(valor) > 4 {
			ultimos = valor[len(valor)-4:]
		}
		return partes[1] + partes[2] + "••••" + ultimos
	})
}

// mascararTelefone mantém só os 4 últimos dígitos no registro.
func mascararTelefone(t string) string {
	digitos := regexp.MustCompile(`\D`).ReplaceAllString(t, "")
	if len(digitos) <= 4 {
		return t
	}
	return "••••" + digitos[len(digitos)-4:]
}

// ---------- leitura da entrada ----------

func lerLigacaoJSON(dados []byte) (Ligacao, error) {
	var lig Ligacao
	dec := json.NewDecoder(strings.NewReader(string(dados)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&lig); err != nil {
		return lig, fmt.Errorf("JSON da ligação inválido: %w", err)
	}
	return lig, nil
}

var (
	reCabecalho = regexp.MustCompile(`(?i)^(contato|empresa|telefone|email|data|canal|consentimento|duracao_seg)\s*:\s*(.+)$`)
	reFalaTempo = regexp.MustCompile(`^\[(\d{1,2}):(\d{2})(?::(\d{2}))?\]\s*([^:]{1,60}):\s*(.+)$`)
	reFala      = regexp.MustCompile(`^([^:]{1,60}):\s*(.+)$`)
)

// lerLigacaoTexto lê o formato texto:
//
//	Contato: Marina Duarte
//	Empresa: Padaria Trigo Real
//	Data: 2026-12-15
//	Consentimento: sim
//	[00:12] Marina: Bom dia...
//	Você: Bom dia, Marina...
func lerLigacaoTexto(texto string) (Ligacao, error) {
	var lig Ligacao
	for _, linhaBruta := range strings.Split(texto, "\n") {
		linha := strings.TrimSpace(linhaBruta)
		if linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}
		if m := reCabecalho.FindStringSubmatch(linha); m != nil && len(lig.Falas) == 0 {
			valor := strings.TrimSpace(m[2])
			switch normalizar(m[1]) {
			case "contato":
				lig.Contato.Nome = valor
			case "empresa":
				lig.Contato.Empresa = valor
			case "telefone":
				lig.Contato.Telefone = valor
			case "email":
				lig.Contato.Email = valor
			case "data":
				lig.Data = valor
			case "canal":
				lig.Canal = valor
			case "consentimento":
				v := normalizar(valor)
				lig.Consentimento = v == "sim" || v == "true" || v == "registrado"
			case "duracao_seg":
				lig.DuracaoSeg, _ = strconv.Atoi(valor)
			}
			continue
		}
		if m := reFalaTempo.FindStringSubmatch(linha); m != nil {
			seg := 0
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			if m[3] != "" {
				c, _ := strconv.Atoi(m[3])
				seg = a*3600 + b*60 + c
			} else {
				seg = a*60 + b
			}
			lig.Falas = append(lig.Falas, Fala{
				Falante: strings.TrimSpace(m[4]), Texto: strings.TrimSpace(m[5]), TempoSeg: seg,
			})
			continue
		}
		if m := reFala.FindStringSubmatch(linha); m != nil {
			lig.Falas = append(lig.Falas, Fala{
				Falante: strings.TrimSpace(m[1]), Texto: strings.TrimSpace(m[2]),
			})
			continue
		}
		return lig, fmt.Errorf("linha não reconhecida na transcrição: %q", linha)
	}
	return lig, nil
}

// lerLigacao detecta JSON (começa com {) ou texto.
func lerLigacao(dados []byte) (Ligacao, error) {
	aparado := strings.TrimSpace(string(dados))
	if strings.HasPrefix(aparado, "{") {
		return lerLigacaoJSON(dados)
	}
	return lerLigacaoTexto(string(dados))
}

// ---------- prazos relativos ----------

var diasSemana = map[string]time.Weekday{
	"domingo": time.Sunday, "segunda": time.Monday, "terca": time.Tuesday,
	"quarta": time.Wednesday, "quinta": time.Thursday, "sexta": time.Friday,
	"sabado": time.Saturday,
}

var (
	reEmDias = regexp.MustCompile(`\bem\s+(\d{1,2})\s+dias?\b`)
	reDiaMes = regexp.MustCompile(`\bdia\s+(\d{1,2})(?:/(\d{1,2}))?\b`)
	reDataBR = regexp.MustCompile(`\b(\d{1,2})/(\d{1,2})(?:/(\d{2,4}))?\b`)
)

// extrairPrazo procura "amanhã", "até sexta", "em 3 dias", "dia 20",
// "20/12" numa frase e devolve a data (AAAA-MM-DD) a partir da
// data da ligação. Sem prazo reconhecível, devolve "".
func extrairPrazo(frase string, base time.Time) string {
	n := normalizar(frase)
	formato := "2006-01-02"
	switch {
	case strings.Contains(n, "hoje"):
		return base.Format(formato)
	case strings.Contains(n, "amanha"):
		return base.AddDate(0, 0, 1).Format(formato)
	case strings.Contains(n, "semana que vem") || strings.Contains(n, "proxima semana"):
		return base.AddDate(0, 0, 7).Format(formato)
	}
	if m := reEmDias.FindStringSubmatch(n); m != nil {
		d, _ := strconv.Atoi(m[1])
		return base.AddDate(0, 0, d).Format(formato)
	}
	if m := reDataBR.FindStringSubmatch(n); m != nil {
		dia, _ := strconv.Atoi(m[1])
		mes, _ := strconv.Atoi(m[2])
		ano := base.Year()
		if m[3] != "" {
			ano, _ = strconv.Atoi(m[3])
			if ano < 100 {
				ano += 2000
			}
		}
		data := time.Date(ano, time.Month(mes), dia, 0, 0, 0, 0, time.UTC)
		if m[3] == "" && data.Before(base) {
			data = data.AddDate(1, 0, 0)
		}
		return data.Format(formato)
	}
	if m := reDiaMes.FindStringSubmatch(n); m != nil {
		dia, _ := strconv.Atoi(m[1])
		mes := int(base.Month())
		if m[2] != "" {
			mes, _ = strconv.Atoi(m[2])
		}
		data := time.Date(base.Year(), time.Month(mes), dia, 0, 0, 0, 0, time.UTC)
		if !data.After(base) {
			data = data.AddDate(0, 1, 0)
		}
		return data.Format(formato)
	}
	for nome, dia := range diasSemana {
		if strings.Contains(n, nome) {
			delta := (int(dia) - int(base.Weekday()) + 7) % 7
			if delta == 0 {
				delta = 7 // "até sexta" dito na sexta = sexta que vem
			}
			return base.AddDate(0, 0, delta).Format(formato)
		}
	}
	return ""
}

// ---------- sentimento por léxico ----------

var lexicoPositivo = map[string]bool{
	"otimo": true, "otima": true, "excelente": true, "perfeito": true,
	"perfeita": true, "obrigado": true, "obrigada": true, "satisfeito": true,
	"satisfeita": true, "gostei": true, "resolveu": true, "rapido": true,
	"confianca": true, "maravilha": true, "parabens": true, "feliz": true,
	"adoramos": true, "recomendo": true, "funcionou": true, "aprovado": true,
}

var lexicoNegativo = map[string]bool{
	"problema": true, "atraso": true, "atrasado": true, "atrasada": true,
	"insatisfeito": true, "insatisfeita": true, "reclamacao": true,
	"erro": true, "quebrou": true, "demorou": true, "frustrado": true,
	"frustrada": true, "cancelo": true, "cancelar": true, "pessimo": true,
	"ruim": true, "falha": true, "falhou": true, "preocupado": true,
	"preocupada": true, "urgente": true, "decepcionado": true,
}

// analisarSentimento conta termos do léxico nas falas do CONTATO
// (quem não é "Você"/atendente), com negação simples: "não gostei"
// inverte o termo seguinte. É léxico, não leitura de mente — o
// registro diz isso com todas as letras.
func analisarSentimento(lig Ligacao) Sentimento {
	pos, neg := 0, 0
	termosVistos := map[string]bool{}
	for _, fala := range lig.Falas {
		if ehAtendente(fala.Falante) {
			continue
		}
		pals := palavrasDe(fala.Texto)
		for i, p := range pals {
			sinal := 0
			if lexicoPositivo[p] {
				sinal = 1
			} else if lexicoNegativo[p] {
				sinal = -1
			}
			if sinal == 0 {
				continue
			}
			if i > 0 && (pals[i-1] == "nao" || pals[i-1] == "nunca" || pals[i-1] == "nem") {
				sinal = -sinal
			}
			if sinal > 0 {
				pos++
			} else {
				neg++
			}
			termosVistos[p] = true
		}
	}
	termos := make([]string, 0, len(termosVistos))
	for t := range termosVistos {
		termos = append(termos, t)
	}
	sort.Strings(termos)
	pontos := pos - neg
	rotulo := "neutro"
	if pontos >= 2 {
		rotulo = "positivo"
	} else if pontos <= -2 {
		rotulo = "negativo"
	}
	return Sentimento{
		Rotulo: rotulo, Pontuacao: pontos, Positivos: pos, Negativos: neg,
		Termos:     termos,
		Explicacao: fmt.Sprintf("léxico pt-BR nas falas do contato: %d termo(s) positivo(s), %d negativo(s) — contagem de palavras, não diagnóstico de humor", pos, neg),
	}
}

func ehAtendente(falante string) bool {
	n := normalizar(strings.TrimSpace(falante))
	return n == "voce" || n == "atendente" || n == "eu" || n == "suporte" || n == "vendas"
}

// ---------- tópicos, resumo, compromissos ----------

var topicosConhecidos = []struct {
	Nome     string
	Palavras []string
}{
	{"preço e proposta", []string{"preco", "proposta", "desconto", "orcamento", "valor", "custa"}},
	{"prazo e entrega", []string{"prazo", "entrega", "entregar", "chega", "envio"}},
	{"contrato", []string{"contrato", "assinar", "assinatura", "renovacao", "renovar"}},
	{"pagamento", []string{"pagamento", "boleto", "pix", "fatura", "parcela"}},
	{"suporte e problema", []string{"problema", "erro", "falha", "suporte", "quebrou", "defeito"}},
	{"agendamento", []string{"agendar", "reuniao", "visita", "horario", "marcar"}},
}

func detectarTopicos(lig Ligacao) []string {
	contagem := map[string]int{}
	for _, fala := range lig.Falas {
		pals := map[string]bool{}
		for _, p := range palavrasDe(fala.Texto) {
			pals[p] = true
		}
		for _, topico := range topicosConhecidos {
			for _, chave := range topico.Palavras {
				if pals[chave] {
					contagem[topico.Nome]++
					break
				}
			}
		}
	}
	type par struct {
		nome string
		n    int
	}
	pares := []par{}
	for nome, n := range contagem {
		pares = append(pares, par{nome, n})
	}
	sort.Slice(pares, func(i, j int) bool {
		if pares[i].n != pares[j].n {
			return pares[i].n > pares[j].n
		}
		return pares[i].nome < pares[j].nome
	})
	topicos := []string{}
	for _, p := range pares {
		topicos = append(topicos, p.nome)
	}
	return topicos
}

// frasesDe quebra uma fala em frases (., !, ?).
func frasesDe(texto string) []string {
	partes := regexp.MustCompile(`[.!?]+`).Split(texto, -1)
	frases := []string{}
	for _, p := range partes {
		p = strings.TrimSpace(p)
		if len(palavrasDe(p)) >= 3 {
			frases = append(frases, p)
		}
	}
	return frases
}

var palavrasChaveResumo = map[string]bool{
	"proposta": true, "preco": true, "prazo": true, "contrato": true,
	"entrega": true, "desconto": true, "pagamento": true, "problema": true,
	"combinado": true, "decidido": true, "renovacao": true, "visita": true,
}

// resumir monta um resumo EXTRATIVO: as 3 frases de maior peso
// (palavras-chave do domínio), na ordem em que foram ditas.
// Nenhuma frase é inventada — todas saem da transcrição.
func resumir(lig Ligacao) string {
	type candidata struct {
		ordem, peso int
		frase       string
	}
	candidatas := []candidata{}
	ordem := 0
	for _, fala := range lig.Falas {
		for _, frase := range frasesDe(fala.Texto) {
			peso := 0
			for _, p := range palavrasDe(frase) {
				if palavrasChaveResumo[p] {
					peso += 2
				}
			}
			if strings.Contains(normalizar(frase), "combinado") {
				peso += 3
			}
			candidatas = append(candidatas, candidata{ordem, peso, mascararSegredos(frase)})
			ordem++
		}
	}
	if len(candidatas) == 0 {
		return "Transcrição sem frases aproveitáveis para resumo."
	}
	ranking := append([]candidata(nil), candidatas...)
	sort.SliceStable(ranking, func(i, j int) bool { return ranking[i].peso > ranking[j].peso })
	escolhidas := ranking
	if len(escolhidas) > 3 {
		escolhidas = escolhidas[:3]
	}
	sort.Slice(escolhidas, func(i, j int) bool { return escolhidas[i].ordem < escolhidas[j].ordem })
	partes := []string{}
	for _, c := range escolhidas {
		partes = append(partes, c.frase+".")
	}
	return strings.Join(partes, " ")
}

var marcadoresCompromisso = []string{
	"vou ", "vamos ", "ficou combinado", "combinado", "me comprometo",
	"eu envio", "eu mando", "eu ligo", "eu retorno", "eu confirmo",
	"eu agendo", "pode deixar", "garanto", "prometo",
}

var marcadoresAcao = []string{
	"preciso que", "pode me", "pode enviar", "pode mandar",
	"pode ligar", "pode confirmar", "por favor", "favor ", "consegue ",
	"me manda", "me envia", "me liga", "me retorna", "fica de ",
	"nao esqueca", "lembra de",
}

func contemMarcador(fraseNorm string, marcadores []string) bool {
	for _, m := range marcadores {
		if strings.Contains(fraseNorm, m) {
			return true
		}
	}
	return false
}

// extrairCompromissosEAcoes varre as frases: promessa de quem fala
// vira compromisso; pedido dirigido ao outro vira item de ação do
// outro lado da linha (atendente ↔ contato).
func extrairCompromissosEAcoes(lig Ligacao, base time.Time) ([]Compromisso, []ItemAcao) {
	compromissos := []Compromisso{}
	acoes := []ItemAcao{}
	vistos := map[string]bool{}
	for _, fala := range lig.Falas {
		for _, frase := range frasesDe(fala.Texto) {
			norm := " " + normalizar(frase) + " "
			chave := normalizar(fala.Falante) + "|" + norm
			if vistos[chave] {
				continue
			}
			prazo := extrairPrazo(frase, base)
			trecho := mascararSegredos(frase)
			switch {
			case contemMarcador(norm, marcadoresAcao) && !strings.Contains(norm, "vou "):
				responsavel := lig.Contato.Nome
				if !ehAtendente(fala.Falante) {
					responsavel = "Você"
				}
				acoes = append(acoes, ItemAcao{
					Responsavel: responsavel, OQue: trecho, Prazo: prazo, Trecho: trecho,
				})
				vistos[chave] = true
			case contemMarcador(norm, marcadoresCompromisso):
				compromissos = append(compromissos, Compromisso{
					Quem: fala.Falante, OQue: trecho, Prazo: prazo, Trecho: trecho,
				})
				vistos[chave] = true
			}
		}
	}
	return compromissos, acoes
}

// ---------- registro completo ----------

func analisar(lig Ligacao) (RegistroCRM, error) {
	if strings.TrimSpace(lig.Contato.Nome) == "" {
		return RegistroCRM{}, fmt.Errorf("contato sem nome: o registro de CRM precisa saber de quem é a ligação")
	}
	if len(lig.Falas) == 0 {
		return RegistroCRM{}, fmt.Errorf("transcrição sem falas: nada para registrar")
	}
	if !lig.Consentimento {
		return RegistroCRM{}, fmt.Errorf("consentimento não registrado: declare consentimento=true (JSON) ou 'Consentimento: sim' (texto) só se a gravação/transcrição foi consentida — sem isso a Ponte de Voz não processa a ligação")
	}
	base, err := time.Parse("2006-01-02", lig.Data)
	if err != nil {
		return RegistroCRM{}, fmt.Errorf("data inválida %q: use AAAA-MM-DD", lig.Data)
	}
	for i, fala := range lig.Falas {
		if strings.TrimSpace(fala.Falante) == "" || strings.TrimSpace(fala.Texto) == "" {
			return RegistroCRM{}, fmt.Errorf("fala %d sem falante ou sem texto", i+1)
		}
	}

	compromissos, acoes := extrairCompromissosEAcoes(lig, base)
	sentimento := analisarSentimento(lig)

	proximos := []string{}
	for _, c := range compromissos {
		passo := fmt.Sprintf("%s: %s", c.Quem, c.OQue)
		if c.Prazo != "" {
			passo += " (até " + c.Prazo + ")"
		}
		proximos = append(proximos, passo)
	}
	for _, a := range acoes {
		passo := fmt.Sprintf("%s: %s", a.Responsavel, a.OQue)
		if a.Prazo != "" {
			passo += " (até " + a.Prazo + ")"
		}
		proximos = append(proximos, passo)
	}
	if len(proximos) == 0 {
		proximos = append(proximos, "Nenhum compromisso detectado na transcrição — confira a conversa e registre o próximo passo à mão.")
	}

	// Follow-up: o prazo mais próximo entre compromissos/ações;
	// sem prazo, 2 dias depois da ligação.
	follow := FollowUp{Data: base.AddDate(0, 0, 2).Format("2006-01-02"),
		Motivo: "sem prazo dito na ligação: retomar em 2 dias"}
	menor := ""
	for _, c := range compromissos {
		if c.Prazo != "" && (menor == "" || c.Prazo < menor) {
			menor = c.Prazo
			follow = FollowUp{Data: c.Prazo, Motivo: "prazo do compromisso de " + c.Quem + ": " + c.OQue}
		}
	}
	for _, a := range acoes {
		if a.Prazo != "" && (menor == "" || a.Prazo < menor) {
			menor = a.Prazo
			follow = FollowUp{Data: a.Prazo, Motivo: "prazo do item de ação de " + a.Responsavel + ": " + a.OQue}
		}
	}

	alertas := []string{}
	if sentimento.Rotulo == "negativo" {
		alertas = append(alertas, "sentimento negativo pelo léxico: vale um retorno de cuidado antes do follow-up")
	}
	if lig.Contato.Telefone == "" && lig.Contato.Email == "" {
		alertas = append(alertas, "contato sem telefone nem e-mail: o CRM fica sem caminho de retorno")
	}
	if len(compromissos) == 0 && len(acoes) == 0 {
		alertas = append(alertas, "nenhum compromisso ou item de ação detectado: confira se a transcrição está completa")
	}

	palavrasPorQuem := map[string]int{}
	totalPalavras := 0
	for _, fala := range lig.Falas {
		n := len(palavrasDe(fala.Texto))
		palavrasPorQuem[fala.Falante] += n
		totalPalavras += n
	}

	contato := lig.Contato
	contato.Telefone = mascararTelefone(contato.Telefone)

	return RegistroCRM{
		Contato:        contato,
		Data:           lig.Data,
		DuracaoSeg:     lig.DuracaoSeg,
		Canal:          lig.Canal,
		Resumo:         resumir(lig),
		Topicos:        detectarTopicos(lig),
		Sentimento:     sentimento,
		Compromissos:   compromissos,
		ItensDeAcao:    acoes,
		ProximosPassos: proximos,
		FollowUp:       follow,
		Alertas:        alertas,
		Estatisticas: Estatisticas{
			Falas: len(lig.Falas), Palavras: totalPalavras,
			PalavrasPorQuem: palavrasPorQuem,
		},
		Origem: "transcrição local fornecida pelo usuário (este agente não grava nem transcreve áudio)",
	}, nil
}

// relatorioTexto formata o registro como ficha legível.
func relatorioTexto(r RegistroCRM) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 636 · Ponte de Voz — registro de CRM\n")
	fmt.Fprintf(&b, "Contato: %s", r.Contato.Nome)
	if r.Contato.Empresa != "" {
		fmt.Fprintf(&b, " (%s)", r.Contato.Empresa)
	}
	fmt.Fprintf(&b, "\nData: %s", r.Data)
	if r.DuracaoSeg > 0 {
		fmt.Fprintf(&b, " · duração %dmin%02ds", r.DuracaoSeg/60, r.DuracaoSeg%60)
	}
	if r.Canal != "" {
		fmt.Fprintf(&b, " · canal %s", r.Canal)
	}
	fmt.Fprintf(&b, "\nTelefone (mascarado): %s\n", ouTraco(r.Contato.Telefone))
	fmt.Fprintf(&b, "\nResumo (extrativo, frases da própria transcrição):\n  %s\n", r.Resumo)
	fmt.Fprintf(&b, "\nTópicos: %s\n", strings.Join(r.Topicos, ", "))
	fmt.Fprintf(&b, "Sentimento: %s (%+d) — %s\n", r.Sentimento.Rotulo, r.Sentimento.Pontuacao, r.Sentimento.Explicacao)
	fmt.Fprintf(&b, "\nCompromissos (%d):\n", len(r.Compromissos))
	for _, c := range r.Compromissos {
		fmt.Fprintf(&b, "  • %s — %s%s\n", c.Quem, c.OQue, sufixoPrazo(c.Prazo))
	}
	fmt.Fprintf(&b, "\nItens de ação (%d):\n", len(r.ItensDeAcao))
	for _, a := range r.ItensDeAcao {
		fmt.Fprintf(&b, "  • %s — %s%s\n", a.Responsavel, a.OQue, sufixoPrazo(a.Prazo))
	}
	fmt.Fprintf(&b, "\nPróximos passos:\n")
	for _, p := range r.ProximosPassos {
		fmt.Fprintf(&b, "  → %s\n", p)
	}
	fmt.Fprintf(&b, "\nFollow-up: %s — %s\n", r.FollowUp.Data, r.FollowUp.Motivo)
	for _, alerta := range r.Alertas {
		fmt.Fprintf(&b, "⚠ %s\n", alerta)
	}
	fmt.Fprintf(&b, "\n%d falas · %d palavras · origem: %s\n",
		r.Estatisticas.Falas, r.Estatisticas.Palavras, r.Origem)
	return b.String()
}

func ouTraco(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func sufixoPrazo(prazo string) string {
	if prazo == "" {
		return ""
	}
	return " [prazo " + prazo + "]"
}
