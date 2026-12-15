package main

// Demo determinística offline: ligação fictícia fixa, data de
// referência fixa (2026-12-15, terça-feira). Mesma saída em qualquer
// máquina, sem rede, sem relógio.

func ligacaoDemo() Ligacao {
	return Ligacao{
		Contato: Contato{
			Nome: "Marina Duarte", Empresa: "Padaria Trigo Real",
			Telefone: "+55 11 98765-4321", Email: "marina@trigoreal.exemplo",
		},
		Data: "2026-12-15", DuracaoSeg: 754, Canal: "telefone",
		Consentimento: true,
		Falas: []Fala{
			{Falante: "Você", TempoSeg: 0, Texto: "Bom dia, Marina. Posso gravar a ligação para registrar no CRM?"},
			{Falante: "Marina", TempoSeg: 8, Texto: "Bom dia! Pode sim, obrigada pelo retorno rápido. A proposta nova ficou ótima para a padaria."},
			{Falante: "Marina", TempoSeg: 40, Texto: "Só fiquei preocupada com o prazo de entrega do forno, porque o atraso da semana passada nos deixou sem pão no sábado."},
			{Falante: "Você", TempoSeg: 75, Texto: "Entendo. Eu confirmo a entrega até sexta e vou enviar o contrato revisado amanhã, com o desconto combinado."},
			{Falante: "Marina", TempoSeg: 120, Texto: "Perfeito. Por favor, me manda também o boleto da primeira parcela quando enviar o contrato."},
			{Falante: "Você", TempoSeg: 150, Texto: "Combinado. Vou agendar a visita de instalação para o dia 22 e te ligo em 2 dias para confirmar o horário."},
			{Falante: "Marina", TempoSeg: 210, Texto: "Excelente, estou satisfeita com o atendimento. Pode deixar que eu assino o contrato assim que chegar."},
			{Falante: "Você", TempoSeg: 260, Texto: "Obrigado pela confiança, Marina. Qualquer problema, me liga direto."},
		},
	}
}

func registroDemo() RegistroCRM {
	r, err := analisar(ligacaoDemo())
	if err != nil {
		panic(err) // a demo é fixa e válida; erro aqui é bug
	}
	return r
}

func rodarDemo() string {
	return relatorioTexto(registroDemo())
}
