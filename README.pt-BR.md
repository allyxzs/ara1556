<p align="center"><img src="assets/demo.gif" alt="ARA 1556 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1556 logo" width="120"></p>

# ARA 1556 — Construtor de Petição

**Meta de assinaturas, canais e o dia de cruzar a linha — num pergaminho só.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1556/actions/workflows/ci.yml/badge.svg)

## O que faz

Acompanha uma petição por canais de coleta: progresso até a meta, assinaturas restantes, ritmo diário, dia projetado de conclusão e se o prazo é alcançável.

- Dashboard escuro de vidro único: signature scroll, acento #f472b6
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código
- Ressalva jurídica honesta na interface e nos três READMEs

## Interface

![ARA 1556](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1556 demo
./bin/ara1556 track exemplo/petition.json
./bin/ara1556 grafico assets/grafico.svg
./bin/ara1556 serve   # http://127.0.0.1:15560
make check
```

## Demo determinística

```text
ARA 1556 — Petition Builder (demo, 2026-12-18)
- Street stalls                1240 signatures · 85/day · 29.6% of total
- Online form                  2310 signatures · 160/day · 55.1% of total
- Campus                       640 signatures · 45/day · 15.3% of total
score 84/100 · 83.8% · 4190 · 5000 · 810 · 3
```

## Exemplo de entrada

[`exemplo/petition.json`](exemplo/petition.json) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1556","porta":15560}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/track` | analyze JSON like the example |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Apenas ajuda de planejamento — isto não é aconselhamento jurídico e não substitui advogado, contador ou órgão oficial qualificado. Regras, prazos e formulários variam por local e mudam com o tempo; confirme em fontes oficiais antes de agir.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
