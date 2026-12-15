<p align="center">
  <img src="assets/demo.gif" width="820" alt="Telefone de disco de baquelite do ARA 636: o disco gira e as fichas do registro de CRM aparecem no fichário rotativo de contatos">
</p>

<p align="center">
  <img src="assets/logo.svg" width="96" alt="Telefone de disco preto de baquelite com o número 636 no centro do disco">
</p>

<h1 align="center">ARA 636 · Ponte de Voz</h1>

<p align="center"><em>Ligações transcritas e registradas no CRM — o disco gira, a ficha entra no fichário.</em></p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Telefone de baquelite ao lado do bloco de recados com a transcrição e do fichário rotativo com as fichas da Marina Duarte">
</p>

A **Ponte de Voz** é o agente **636** da família ARA **6xx de
Automação & Integrações**. Ela pega a **transcrição local de uma
ligação** — o texto que você já tem, em JSON ou em texto com
metadados — e a transforma num **registro de CRM** pronto para
arquivar: contato, resumo, tópicos, sentimento, compromissos, itens
de ação, próximos passos e data de follow-up. Tudo **na sua
máquina**: Go só com a biblioteca padrão, sem nuvem, sem conta, sem
telemetria, servidor só em `127.0.0.1:6360`.

> **O que ela não faz:** não grava ligação, não transcreve áudio,
> não liga para ninguém e não envia nada para CRM nenhum. A entrada
> é a transcrição que já existe; a saída é a ficha, para você
> importar ou colar onde quiser.
>
> **Consentimento:** a ponte só processa ligação com consentimento
> registrado (`"consentimento": true` no JSON ou `Consentimento: sim`
> no texto). Sem isso, ela recusa — gravar e transcrever conversa
> alheia sem consentimento é problema de quem gravou, e o agente não
> ajuda a fingir que não.

## A ligação de demonstração

`./bin/ara636 demo` roda a ligação fictícia fixa de
[`exemplo/ligacao-exemplo.json`](exemplo/ligacao-exemplo.json)
(Marina Duarte, da Padaria Trigo Real, em 2026-12-15) e imprime
sempre os mesmos valores, em qualquer máquina ou clone:

| Medida | Valor |
|---|---|
| Falas / palavras | **8 falas · 128 palavras** |
| Sentimento do contato | **positivo (+4)** — 6 termos positivos, 2 negativos no léxico |
| Tópicos | contrato, prazo e entrega, preço e proposta, agendamento, pagamento, suporte e problema |
| Compromissos | **3** (contrato revisado até **2026-12-16**, visita dia 22 com retorno em 2 dias, assinatura pela Marina) |
| Itens de ação | **2** (enviar o boleto; Marina ligar se houver problema) |
| Follow-up | **2026-12-16** — o prazo mais próximo dito na ligação |

O resumo é **extrativo**: são frases da própria transcrição,
escolhidas por peso (palavras-chave do domínio), nunca texto
inventado. O sentimento é **contagem de léxico** pt-BR nas falas do
contato (com negação simples: "não gostei" inverte) — um termômetro
grosseiro e honesto, não leitura de mente. Prazos ditos em voz alta
("amanhã", "até sexta", "em 2 dias", "dia 22", "20/12") viram datas
calculadas a partir do dia da ligação.

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Gráfico gerado pelo próprio ARA 636: tópicos da ligação em barras, régua de sentimento com agulha e palavras por falante">
</p>

## O formato da transcrição

JSON (ver [`exemplo/ligacao-exemplo.json`](exemplo/ligacao-exemplo.json)):

```json
{
  "contato": {"nome": "Marina Duarte", "empresa": "Padaria Trigo Real",
              "telefone": "+55 11 98765-4321"},
  "data": "2026-12-15",
  "duracao_seg": 754,
  "canal": "telefone",
  "consentimento": true,
  "falas": [
    {"falante": "Você", "tempo_seg": 0, "texto": "Bom dia, Marina…"},
    {"falante": "Marina", "tempo_seg": 8, "texto": "Bom dia! Pode sim…"}
  ]
}
```

Ou texto com metadados (ver
[`exemplo/transcricao-exemplo.txt`](exemplo/transcricao-exemplo.txt)) —
cabeçalhos `Contato:`, `Empresa:`, `Telefone:`, `Email:`, `Data:`,
`Canal:`, `Consentimento:` e falas `Nome: texto`, com tempo opcional
`[mm:ss] Nome: texto`. Quem atende deve se chamar `Você` (ou
`atendente`, `suporte`, `vendas`): é assim que a ponte sabe de que
lado da linha está cada promessa e de quem é o sentimento medido.

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências):

```sh
./bin/ara636 demo                                   # ligação fictícia, offline
./bin/ara636 registrar exemplo/ligacao-exemplo.json # ficha legível
./bin/ara636 registrar minha-ligacao.txt --json     # JSON para importar no CRM
./bin/ara636 serve                                  # telefone web em http://127.0.0.1:6360
./bin/ara636 grafico                                # regrava assets/grafico.svg
make check                                          # vet + testes + gráfico com diff + exemplos
```

Na página web, o objeto é um **telefone de disco preto de
baquelite** com o **fichário rotativo de contatos** ao lado: cole a
transcrição no bloco de recados, gire o disco (clique nele ou no
botão) e o registro entra como fichas novas no fichário.

## API local

Só em `127.0.0.1:6360`, sem rede externa, corpo limitado a 1 MiB:

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara636","porta":6360,…}` |
| `GET /api/demo` | a ligação fictícia e o registro dela |
| `POST /api/registrar` | a ligação em JSON, ou `{"texto":"…"}` no formato texto → `{ok, registro, relatorio}` |

## Privacidade

- Nada sai da máquina: sem CDN, sem telemetria, sem chamada externa.
- O telefone do contato aparece **mascarado** no registro (só os 4
  últimos dígitos) e segredos citados na conversa (`token: …`,
  `senha …`) são mascarados na ficha e no resumo.
- O registro não é gravado em disco pelo agente: ele imprime ou
  devolve, e você decide onde arquivar.

## Testes

```sh
make test    # go vet + go test ./... -count=1
make check   # + gráfico determinístico (diff) + exemplos JSON e texto
```

Os testes cobrem o núcleo (prazos relativos, sentimento com
negação, compromissos × itens de ação, máscaras, resumo extrativo,
recusa sem consentimento), a equivalência entre os formatos JSON e
texto, o gráfico determinístico e o servidor (health, demo, POST,
página, métodos e rotas erradas).

## Licença

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
