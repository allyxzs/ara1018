# ARA 1018 — Urban Climate Guardian

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1018 logo">

> **The civil-defense risk matrix for your neighbourhood** — heat wave,
> flooding, windstorm and drought scored with traffic lights, plus a
> prioritised prevention checklist. Local, private, trilingual (EN/PT/ES).

## What it does

You describe an urban scenario — heat (°C), rain in 24 h (mm), wind (km/h),
dry days, share of vulnerable people (%) and drainage quality — and ARA 1018
scores four hazards from 0 to 100, each with a green/amber/red traffic light
(verde/âmbar/vermelho), an overall score (60% of the worst hazard + 40% of
the average) and prevention actions in priority order. Drainage and
vulnerability raise the flood score; vulnerability raises heat exposure;
drought combines dry days with heat stress.

The web page is a dark civil-defense dashboard (red/amber accent, glass
cards) whose hero is the risk matrix with traffic lights next to the
prevention checklist. Interface fully in English (default), Portuguese and
Spanish, with a visible EN/PT/ES selector and the preference saved in
`localStorage`.

## Real demo output

`./bin/ara1018 demo` (deterministic, offline, fictional neighbourhood,
reference date 2026-12-17):

```text
ARA 1018 — Urban Climate Guardian · deterministic demo (fictional neighbourhood, reference date 2026-12-17)
heat_c=38.5 rain_mm_24h=92 wind_kmh=68 dry_days=21 vulnerable_pct=34 drainage=poor
🔴 Heat wave         70.1/100  red (vermelho)
🟠 Flooding          62.3/100  amber (âmbar)
🟠 Windstorm         42.2/100  amber (âmbar)
🟠 Drought           40.4/100  amber (âmbar)
overall: 63.6/100 — amber (âmbar)
1. [heat] Open cooling points and check on elderly and vulnerable neighbours today
2. [heat] Suspend outdoor exertion at peak heat; guarantee water and shade for outdoor workers
3. [flood] Inspect drains, keep documents and medicines in a waterproof grab bag
4. [wind] Trim risky branches and check awnings and antennas
5. [drought] Reduce non-essential water use and monitor reservoir levels
Local prevention estimate only — not an official alert. In an emergency, contact civil defense, firefighters or official agencies.
```

![print](assets/print.png)

![chart](assets/grafico.svg)

## How to run

Requires Go 1.22+ (standard library only, zero dependencies).

```bash
./bin/ara1018 demo                      # deterministic demo
./bin/ara1018 demo --lang pt            # demo in Portuguese (--lang en|pt|es)
./bin/ara1018 assess exemplo/cenario.json   # assess a scenario JSON (JSON out)
./bin/ara1018 grafico assets/grafico.svg    # regenerate the SVG chart
./bin/ara1018 serve                     # web UI at http://127.0.0.1:10180
./bin/ara1018 --version
make check                              # vet + tests + chart diff + demo + assess
```

Scenario JSON (`exemplo/cenario.json`):

```json
{"heat_c": 38.5, "rain_mm_24h": 92, "wind_kmh": 68, "dry_days": 21, "vulnerable_pct": 34, "drainage": "poor"}
```

`drainage` accepts `"good" | "regular" | "poor"` or a 0–100 quality number.

## API (127.0.0.1:10180)

- `GET /api/health` → `{"ok":true,"agente":"ara1018","porta":10180}`
- `GET /api/demo?lang=en|pt|es` → full demo assessment
- `POST /api/assess` with the scenario JSON (optional `"lang"`) → hazards with
  scores/levels, `overall_score`, `level`/`nivel`, prioritised `actions`

## Tests

```bash
make test   # go vet + go test ./... -count=1
```

Tests cover the scoring core (each hazard can go red alone, calm day green,
drainage/vulnerability effects, validation), the API and page, and the
trilingual rule (three i18n dictionaries with equivalent keys, three linked
READMEs).

## Privacy

Local and private: the server binds only to `127.0.0.1:10180`, no external
network, no CDN, no telemetry, no accounts. Your scenario never leaves your
machine.

## Honest limits

This is a **local prevention estimate with simple, transparent heuristics —
not an official alert and not a forecast**. It uses only the numbers you
type; it does not read weather services, sensors or official bulletins.
Thresholds (green < 35, amber 35–64, red ≥ 65) are a starting point for
neighbourhood prevention, not a substitute for official guidance. **In an
emergency, contact civil defense, firefighters or official agencies** and
follow their instructions.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
