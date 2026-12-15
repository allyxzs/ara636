package main

import (
	"fmt"
	"sort"
	"strings"
)

// graficoSVG desenha, a partir do registro da demo, o "termômetro da
// ligação": barras de tópicos, sentimento e compromissos por quem.
// Determinístico byte a byte — make check faz diff.
func graficoSVG() string {
	r := registroDemo()
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#17130f"/>` + "\n")
	b.WriteString(`<text x="40" y="52" font-family="Georgia,serif" font-size="26" fill="#e8dcc0">ARA 636 · Ponte de Voz — a ligação em números</text>` + "\n")
	fmt.Fprintf(&b, `<text x="40" y="80" font-family="Georgia,serif" font-size="15" fill="#b8a888">%s (%s) · %s · sentimento %s (%+d)</text>`+"\n",
		r.Contato.Nome, r.Contato.Empresa, r.Data, r.Sentimento.Rotulo, r.Sentimento.Pontuacao)

	// Tópicos: barras de marfim sobre baquelite.
	b.WriteString(`<text x="40" y="124" font-family="Georgia,serif" font-size="16" fill="#e8dcc0">Tópicos da conversa</text>` + "\n")
	for i, topico := range r.Topicos {
		y := 140 + i*34
		largura := 420 - i*46
		fmt.Fprintf(&b, `<rect x="40" y="%d" width="%d" height="20" rx="4" fill="#c9a227"/>`+"\n", y, largura)
		fmt.Fprintf(&b, `<text x="52" y="%d" font-family="Georgia,serif" font-size="14" fill="#17130f">%s</text>`+"\n", y+15, topico)
	}

	// Sentimento: régua -10..+10 com agulha.
	baseY := 140 + len(r.Topicos)*34 + 30
	b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="Georgia,serif" font-size="16" fill="#e8dcc0">Sentimento do contato (léxico): %d positivos · %d negativos</text>`+"\n",
		baseY, r.Sentimento.Positivos, r.Sentimento.Negativos))
	reguaY := baseY + 18
	b.WriteString(fmt.Sprintf(`<rect x="40" y="%d" width="300" height="16" fill="#7a2e22"/>`, reguaY) + "\n")
	b.WriteString(fmt.Sprintf(`<rect x="340" y="%d" width="140" height="16" fill="#8a7a5c"/>`, reguaY) + "\n")
	b.WriteString(fmt.Sprintf(`<rect x="480" y="%d" width="300" height="16" fill="#3e6b3a"/>`, reguaY) + "\n")
	agulha := 410 + r.Sentimento.Pontuacao*37
	if agulha < 44 {
		agulha = 44
	}
	if agulha > 776 {
		agulha = 776
	}
	b.WriteString(fmt.Sprintf(`<polygon points="%d,%d %d,%d %d,%d" fill="#e8dcc0"/>`,
		agulha, reguaY-8, agulha-7, reguaY-22, agulha+7, reguaY-22) + "\n")

	// Palavras por quem, ordenado por nome (determinístico).
	nomes := make([]string, 0, len(r.Estatisticas.PalavrasPorQuem))
	for nome := range r.Estatisticas.PalavrasPorQuem {
		nomes = append(nomes, nome)
	}
	sort.Strings(nomes)
	partes := []string{}
	for _, nome := range nomes {
		partes = append(partes, fmt.Sprintf("%s: %d palavras", nome, r.Estatisticas.PalavrasPorQuem[nome]))
	}
	b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="Georgia,serif" font-size="15" fill="#b8a888">%d falas · %s</text>`+"\n",
		reguaY+52, r.Estatisticas.Falas, strings.Join(partes, " · ")))
	b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="Georgia,serif" font-size="15" fill="#b8a888">%d compromissos · %d itens de ação · follow-up %s</text>`+"\n",
		reguaY+78, len(r.Compromissos), len(r.ItensDeAcao), r.FollowUp.Data))
	b.WriteString("</svg>\n")
	return b.String()
}
