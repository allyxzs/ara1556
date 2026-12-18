<p align="center"><img src="assets/demo.gif" alt="ARA 1556 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1556 logo" width="120"></p>

# ARA 1556 — Constructor de Peticiones

**Meta de firmas, canales y el día de cruzar la línea, en un solo pergamino.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1556/actions/workflows/ci.yml/badge.svg)

## Qué hace

Sigue una petición por canales de recolección: avance hacia la meta, firmas restantes, ritmo diario, día proyectado de cierre y si el plazo es alcanzable.

- Panel oscuro de cristal único: signature scroll, acento #f472b6
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código
- Aviso legal honesto en la interfaz y en los tres README

## Interfaz

![ARA 1556](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1556 demo
./bin/ara1556 track exemplo/petition.json
./bin/ara1556 grafico assets/grafico.svg
./bin/ara1556 serve   # http://127.0.0.1:15560
make check
```

## Demo determinista

```text
ARA 1556 — Petition Builder (demo, 2026-12-18)
- Street stalls                1240 signatures · 85/day · 29.6% of total
- Online form                  2310 signatures · 160/day · 55.1% of total
- Campus                       640 signatures · 45/day · 15.3% of total
score 84/100 · 83.8% · 4190 · 5000 · 810 · 3
```

## Ejemplo de entrada

[`exemplo/petition.json`](exemplo/petition.json) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1556","porta":15560}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/track` | analyze JSON like the example |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Solo ayuda de planificación: esto no es asesoramiento legal y no sustituye a un abogado, contador u organismo oficial cualificado. Las reglas, plazos y formularios varían según el lugar y cambian con el tiempo; confirma en fuentes oficiales antes de actuar.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
