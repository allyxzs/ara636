# Changelog

## 1.0.0 — 2026-12-15

- Lançamento do ARA 636 · Ponte de Voz (Go, só biblioteca padrão),
  família 6xx de Automação & Integrações: ligações transcritas e
  registradas no CRM, do jeito local e privado.
- Entrada é a transcrição local já feita (JSON ou texto com
  metadados e tempos `[mm:ss]`): o agente não grava, não transcreve
  áudio e não liga para ninguém. Sem consentimento registrado, ele
  recusa processar a ligação.
- Registro de CRM: contato (telefone mascarado), resumo extrativo
  com frases da própria transcrição, tópicos, sentimento por léxico
  pt-BR nas falas do contato (com negação simples), compromissos e
  itens de ação com prazo calculado ("amanhã", "até sexta", "em 2
  dias", "dia 22"), próximos passos e follow-up no prazo mais próximo.
- Segredos citados na conversa (token, senha, chave) mascarados no
  registro e no relatório.
- Telefone de disco preto de baquelite com fichário rotativo de
  contatos em `127.0.0.1:6360`: girar o disco registra a ligação e
  as fichas entram no fichário. API `/api/health`, `/api/demo` e
  `POST /api/registrar`.
- CLI `demo`, `registrar` (texto ou `--json`), `serve`, `grafico`,
  `versao` e `help`; gráfico SVG gerado pelo próprio código,
  determinístico byte a byte.
