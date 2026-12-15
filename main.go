package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"

const ajuda = `ARA 636 — Ponte de Voz
O telefone de disco que ficha a conversa: ligação transcrita virando registro de CRM.

Uso:
  ara636 demo                          ligação fictícia fixa, offline e determinística
  ara636 registrar <arquivo>           transcrição local (JSON ou texto) → registro de CRM
  ara636 registrar <arquivo> --json    o mesmo registro em JSON (para importar no CRM)
  ara636 serve [porta]                 telefone de baquelite web em http://127.0.0.1:6360
  ara636 grafico [arquivo]             gráfico SVG da demo (padrão: assets/grafico.svg)
  ara636 versao                        mostra a versão
  ara636 help                          esta ajuda

Entrada: transcrição JÁ feita, local — este agente não grava, não
transcreve áudio e não liga para ninguém. Só processa ligação com
consentimento registrado (consentimento: true no JSON, ou
"Consentimento: sim" no texto). Segredos citados na conversa são
mascarados no registro; o telefone aparece só com os 4 últimos dígitos.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 636 Ponte de Voz %s\n", versao)
	case "demo":
		if len(args) > 1 && args[1] == "--json" {
			imprimirJSON(registroDemo())
		} else {
			fmt.Print(rodarDemo())
		}
	case "registrar":
		if err := comandoRegistrar(args[1:]); err != nil {
			falhar(err)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 6360
		if len(args) > 1 {
			var p int
			if _, err := fmt.Sscanf(args[1], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}

func imprimirJSON(valor any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(valor)
}

func comandoRegistrar(args []string) error {
	arquivo := ""
	comoJSON := false
	for _, a := range args {
		switch a {
		case "--json":
			comoJSON = true
		default:
			if arquivo != "" {
				return fmt.Errorf("argumento extra inesperado: %s", a)
			}
			arquivo = a
		}
	}
	if arquivo == "" {
		return fmt.Errorf("informe o arquivo da transcrição (ex.: exemplo/ligacao-exemplo.json)")
	}
	dados, err := os.ReadFile(arquivo)
	if err != nil {
		return err
	}
	lig, err := lerLigacao(dados)
	if err != nil {
		return err
	}
	registro, err := analisar(lig)
	if err != nil {
		return err
	}
	if comoJSON {
		imprimirJSON(registro)
	} else {
		fmt.Print(relatorioTexto(registro))
	}
	return nil
}
