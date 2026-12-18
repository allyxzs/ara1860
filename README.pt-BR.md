<p align="center"><img src="assets/demo.gif" alt="ARA 1860 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1860 logo" width="120"></p>

# ARA 1860 — Cruise Planner

**Portos, tempo em terra e a cabine certa — planejado convés a convés, offline.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1860/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1860 planeja um cruzeiro a partir do itinerário que você fornece: calcula o tempo real em terra por porto (descontando buffers de tender e reembarque), confere se a excursão cabe de verdade, sinaliza escalas curtas e pontua cabines por espaço por preço, convés e posição central.

- Herói em planta de convés do navio: clique num convés para inspecionar
- Tempo útil em terra após buffers de tender/reembarque, checagem de excursão
- Pontuação de valor da cabine (m² por preço, convés, posição central)
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1860](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1860 demo
./bin/ara1860 plan exemplo/cruise.json
./bin/ara1860 grafico assets/grafico.svg
./bin/ara1860 serve   # http://127.0.0.1:18600
make check
```

## Demo determinística

```text
ARA 1860 — Cruise Planner (demo, 2026-12-18) · Adriatic Loop (fictional)
- Valletta     shore 10.0 h · usable 9.2 h · buffer 45 min · excursion 6 h fits
- Kotor        shore 8.0 h · usable 6.5 h · buffer 90 min · excursion 5 h fits
- Dubrovnik    shore 8.5 h · usable 7.8 h · buffer 45 min · excursion 7 h fits
- Corfu        shore 6.0 h · usable 5.2 h · buffer 45 min · excursion 4 h fits
- Bari         shore 3.5 h · usable 2.8 h · buffer 45 min · excursion 3 h does not fit
- Split        shore 11.5 h · usable 10.8 h · buffer 45 min · excursion 8 h fits
  cabin Balcony    deck 10 · 1399 · 21 m2 · score 16.71
  cabin Oceanview  deck  8 · 1199 · 17 m2 · score 15.88
  cabin Inside     deck  6 · 899 · 14 m2 · score 14.67
  cabin Suite      deck 12 · 3299 · 38 m2 · score 10.62
6 ports · total shore 47.5 h · avg usable 7.0 h · best cabin Balcony · 1 short call(s)
warnings: warn_tender, warn_short, warn_excursion
```

## Entrada de exemplo

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1860","porta":18600}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/plan` | planejar um itinerário de cruzeiro (JSON) |

## Testes

```bash
make check
```

Os testes cobrem o núcleo de domínio, a API HTTP e a interface trilíngue (dicionários EN/PT/ES com chaves idênticas, seletor de idioma, três READMEs linkados).

## Privacidade

Tudo roda na sua máquina: o servidor escuta só em `127.0.0.1`, sem telemetria, sem CDN e sem chamadas de rede externas. Suas entradas nunca saem do computador.

## Limites honestos

Apenas ajuda de planejamento, a partir dos dados que você digita: não confere itinerários, preços, disponibilidade, vistos nem regras do porto ao vivo, e os buffers são estimativas — confirme sempre os horários com a companhia e volte antes do horário de reembarque.

## Licença

MIT — veja [LICENSE](LICENSE).
