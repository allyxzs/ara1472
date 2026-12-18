<p align="center"><img src="assets/demo.gif" alt="Demo do ARA 1472" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 1472" width="120"></p>

# ARA 1472 — Observador de Estrelas Variáveis

**Um caderno de observação de curvas de luz: amplitude, dobra em fase e estimativa de período a partir do seu registro de magnitudes — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1472/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1472 guarda um registro de observação de estrela variável (nome da estrela, período conhecido opcional e observações como data juliana + magnitude) e calcula:

- Magnitude média, mais brilhante e mais fraca, amplitude pico a pico e desvio-padrão (lembre: magnitude é invertida — mais brilhante é menor)
- Classificação de variabilidade por amplitude: estável / baixa / moderada / alta
- Curva de luz dobrada em fase no período conhecido ou no estimado
- Estimativa de período Lomb–Scargle simplificada (busca em grade de frequências) quando nenhum período é informado
- Interface de caderno pautado escuro (âmbar `#fde68a`) com a curva por tempo ou por fase, mais brilhante em cima
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

## Interface

![ARA 1472](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só a biblioteca padrão do Go.

```bash
./bin/ara1472 demo
./bin/ara1472 observe exemplo/observacoes.json
./bin/ara1472 grafico assets/grafico.svg
./bin/ara1472 serve   # http://127.0.0.1:14720
make check
```

A CLI aceita `--lang en|pt|es` no título da demo/observe.

## Demo determinística

Estrela sintética fictícia (curva senoidal, período real 4,2 d, época fixa, data de referência 2026-12-18), totalmente offline:

```text
ARA 1472 — Variable Star Observer (demo, 2026-12-18)
Demo Cepheid D-1472 (fictional) · 48 observations over 17.39 d (JD 2461000.500 .. 2461017.890)
mean 8.410 mag · brightest 7.924 · faintest 8.878 · amplitude 0.954 mag · stddev 0.314
period 4.1904 d (estimated) · estimated 4.1904 d · classification moderate_amplitude
```

A estimativa recupera o período sintético de 4,2 d só a partir do registro.

## Exemplo de entrada

Veja [`exemplo/observacoes.json`](exemplo/observacoes.json) — dados fictícios e fixos:

```json
{"star": "Example variable EX-1472 (fictional)", "period_days": 5.366,
 "observations": [{"jd": 2461000.5, "magnitude": 9.1}, {"jd": 2461000.91, "magnitude": 9.37}]}
```

`period_days` é opcional; sem ele, a estimativa Lomb–Scargle é usada na dobra em fase. Mínimo de 3 observações.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1472","porta":14720}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/observe` | corpo = JSON do registro, retorna a análise |

Servidor só em `127.0.0.1:14720`.

## Testes

```bash
make check   # go vet + go test + diff do grafico + demo + observe no exemplo
```

Os testes cobrem estatísticas, classificação, dobra em fase, recuperação de período, validação, a API e a regra trilíngue (chaves idênticas nos dicionários EN/PT/ES; os três READMEs existem e se linkam).

## Privacidade

Local-first: sem chamadas de rede, sem telemetria, sem CDN. Seu registro de observação nunca sai da sua máquina.

## Limites honestos

Caderno local para as observações que você fornece. A estimativa de período é uma busca em grade Lomb–Scargle simplificada e pode sofrer alias (principalmente com amostragem noturna regular); a classificação é só por amplitude e não identifica o tipo da variável. Confirme períodos e tipos em catálogos como VSX/AAVSO antes de publicar ou reportar.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
