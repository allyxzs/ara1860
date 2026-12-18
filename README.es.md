<p align="center"><img src="assets/demo.gif" alt="ARA 1860 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1860 logo" width="120"></p>

# ARA 1860 — Cruise Planner

**Puertos, tiempo en tierra y el camarote adecuado — planificado cubierta a cubierta, sin conexión.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1860/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1860 planifica un crucero a partir del itinerario que proporcionas: calcula el tiempo real en tierra por puerto (descontando márgenes de tender y reembarque), comprueba si la excursión cabe de verdad, señala escalas cortas y puntúa camarotes por espacio por precio, cubierta y posición central.

- Héroe en plano de cubierta del barco: haz clic en una cubierta para inspeccionarla
- Tiempo útil en tierra tras márgenes de tender/reembarque, comprobación de excursión
- Puntuación de valor del camarote (m² por precio, cubierta, posición central)
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1860](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1860 demo
./bin/ara1860 plan exemplo/cruise.json
./bin/ara1860 grafico assets/grafico.svg
./bin/ara1860 serve   # http://127.0.0.1:18600
make check
```

## Demo determinista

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

## Entrada de ejemplo

Consulta [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1860","porta":18600}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/plan` | planificar un itinerario de crucero (JSON) |

## Pruebas

```bash
make check
```

Las pruebas cubren el núcleo de dominio, la API HTTP y la interfaz trilingüe (diccionarios EN/PT/ES con claves idénticas, selector de idioma, tres README enlazados).

## Privacidad

Todo se ejecuta en tu máquina: el servidor escucha solo en `127.0.0.1`, sin telemetría, sin CDN y sin llamadas de red externas. Tus datos nunca salen del ordenador.

## Límites honestos

Solo ayuda de planificación, a partir de los datos que introduces: no comprueba itinerarios, precios, disponibilidad, visados ni normas del puerto en vivo, y los márgenes son estimaciones — confirma siempre los horarios con la naviera y vuelve antes de la hora de reembarque.

## Licencia

MIT — consulta [LICENSE](LICENSE).
