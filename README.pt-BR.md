# ARA 1136 — Guia de Visão

[English](README.md) · **Português** · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="logo ARA 1136" width="120">

> Linguagem simples para os seus olhos — e clareza sobre quando um sintoma não pode esperar.

O ARA 1136 é um guia educativo, local e privado sobre visão (família ARA 11xx — pessoas, cuidado & bem-estar). Ele explica termos comuns em palavras simples — miopia, hipermetropia, astigmatismo, presbiopia, olho seco, a regra 20-20-20 e sinais de alerta — e mapeia sintomas informados para um nível de urgência com motivos e próximos passos. A interface é uma tabela de Snellen moderna em âmbar escuro: fileiras de letras decrescentes que você pode tocar, checklist de sintomas e banner de urgência traduzido. Tudo roda na sua máquina, em inglês, português ou espanhol, sem nuvem e sem telemetria.

> ⚠️ **Ressalva de saúde:** isto é um guia educativo. Ele **não** diagnostica, não prescreve e não substitui oftalmologista ou optometrista. Sintomas súbitos de visão — perda súbita, cortina ou sombra, visão dupla nova — precisam de **atendimento urgente imediato**. Não espere por um aplicativo.

## O que faz

- **Orientação de urgência por sintomas** a partir de 10 códigos de sintomas mais duração em dias, sempre escalando na dúvida:
  - `emergency` — perda súbita de visão, cortina/sombra, visão dupla nova → atendimento agora;
  - `urgent_soon` — flashes/moscas volantes novas, dor ocular, sensibilidade à luz, olho vermelho com dor ou sensibilidade à luz, borrão surgido nos últimos dois dias → no mesmo dia;
  - `book_exam` — borrão gradual, olho vermelho persistente, sintomas leves por mais de um mês → marcar exame de vista;
  - `self_care_routine` — ressecamento ou dor de cabeça de tela isolados → descanso, 20-20-20, exame de rotina.
- **Motivos e próximos passos** como códigos traduzíveis, exibidos em EN/PT/ES.
- **Cartões de temas em linguagem simples**: miopia, hipermetropia, astigmatismo, presbiopia, olho seco, a regra 20-20-20, sinais de alerta.
- **Tabela de Snellen interativa** (apenas ilustração — tamanho de tela e distância fazem dela não um teste de visão).

## Demo

Determinística, offline, data fixa (2026-12-17). Flashes/moscas volantes novas mais borrão recente escalam para atendimento urgente no mesmo dia:

```console
$ ./bin/ara1136 demo --lang pt
ARA 1136 — Guia de Visão (2026-12-17)
sintomas: flashes_floaters, gradual_blur · duracao_dias: 2
urgencia: urgent_soon (Urgente — no mesmo dia)
Por que este nível:
  - Flashes novos ou chuva de moscas volantes pedem exame ocular no mesmo dia.
  - Borrão surgido nos últimos dois dias é tratado como urgente aqui.
Próximos passos:
  - Procure clínica ocular ou pronto atendimento hoje.
  - Evite esfregar o olho e suspenda lentes de contato até ser atendido.
  - Leve seus óculos e uma lista dos remédios que usa.
  - Se piorar ou surgirem sintomas novos, procure atendimento antes.
Temas em linguagem simples: Miopia · Hipermetropia · Astigmatismo · Presbiopia · Sinais de alerta
Limites honestos: isto é um guia educativo. Não diagnostica, não prescreve e não substitui oftalmologista ou optometrista. Sintomas súbitos de visão precisam de atendimento urgente imediato — não espere por um aplicativo.
```

![print](assets/print.png)

![gráfico da escada de urgência](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências). O lançador em `bin/` compila no primeiro uso.

```sh
./bin/ara1136 demo                      # demo determinística (--lang en|pt|es)
./bin/ara1136 guide exemplo/sintomas.json
./bin/ara1136 grafico assets/grafico.svg
./bin/ara1136 serve                     # http://127.0.0.1:11360
./bin/ara1136 --version
make check                              # vet + testes + diff do gráfico + demo + exemplo
```

JSON de entrada (`exemplo/sintomas.json`):

```json
{ "symptoms": ["gradual_blur", "dryness"], "duration_days": 90 }
```

Códigos de sintomas: `sudden_loss`, `curtain`, `double_vision`, `flashes_floaters`, `eye_pain`, `redness`, `light_sensitivity`, `gradual_blur`, `dryness`, `screen_headache`. `duration_days: 0` significa "começou hoje ou não sabe" e escala o borrão em vez de tranquilizar.

## API

Só local, em `127.0.0.1:11360`:

| Endpoint | Descrição |
|---|---|
| `GET /` | Página web trilíngue (EN padrão, PT, ES; preferência em localStorage) |
| `GET /api/health` | `{"ok":true,"agente":"ara1136","porta":11360}` |
| `GET /api/demo` | Resultado fixo da demo em JSON |
| `POST /api/guide` | Corpo `{"symptoms":[...],"duration_days":N}` → urgência, códigos de motivos, próximos passos e temas |

## Testes

```sh
make test    # go vet + go test ./... -count=1
make check   # testes + diff do gráfico determinístico + demo + guia no exemplo
```

Os testes cobrem as regras de urgência (emergência, mesmo dia, marcar exame, autocuidado, escalada por persistência e borrão recente), validação e deduplicação, determinismo do gráfico, a API HTTP e o contrato trilíngue: a página carrega dicionários EN/PT/ES com conjuntos de chaves idênticos e seletor visível, e os três READMEs existem e se linkam.

## Privacidade

Local e privado por desenho: o servidor escuta só em `127.0.0.1:11360`, sem rede externa, sem CDN, sem conta e sem telemetria. Seus sintomas nunca saem da sua máquina.

## Limites honestos

- Apenas educativo: sem diagnóstico, sem prescrição, sem substituir oftalmologista ou optometrista.
- As regras são deliberadamente conservadoras — na dúvida, escalam — mas não enxergam seu olho, seu histórico nem seus remédios.
- A tabela de Snellen é ilustração, não teste de visão.
- Se os sintomas forem súbitos ou estiverem piorando, procure atendimento urgente imediatamente em vez de usar esta ferramenta.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
