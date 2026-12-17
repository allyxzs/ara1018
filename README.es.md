# ARA 1018 — Guardián del Clima Urbano

[English](README.md) · [Português](README.pt-BR.md) · **Español**

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo de ARA 1018">

> **La matriz de riesgos de defensa civil de su barrio** — ola de calor,
> inundación, vendaval y sequía puntuados con semáforos, más una lista de
> prevención priorizada. Local, privado, trilingüe (EN/PT/ES).

## Qué hace

Usted describe un escenario urbano — calor (°C), lluvia en 24 h (mm),
viento (km/h), días secos, porcentaje de personas vulnerables y calidad del
drenaje — y ARA 1018 puntúa cuatro peligros de 0 a 100, cada uno con
semáforo verde/ámbar/rojo, una puntuación general (60% del peor peligro +
40% del promedio) y acciones de prevención en orden de prioridad. El mal
drenaje y la vulnerabilidad elevan la inundación; la vulnerabilidad eleva la
exposición al calor; la sequía combina días secos con estrés térmico.

La página es un panel oscuro de defensa civil (acento rojo/ámbar, tarjetas
de vidrio) cuyo héroe es la matriz de riesgos con semáforos junto a la lista
de prevención. Interfaz completa en inglés (predeterminado), portugués y
español, con selector EN/PT/ES visible y preferencia guardada en
`localStorage`.

## Salida real de la demo

`./bin/ara1018 demo --lang es` (determinista, sin conexión, barrio ficticio,
fecha de referencia 2026-12-17):

```text
ARA 1018 — Guardián del Clima Urbano · demo determinista (barrio ficticio, fecha de referencia 2026-12-17)
heat_c=38.5 rain_mm_24h=92 wind_kmh=68 dry_days=21 vulnerable_pct=34 drainage=poor
🔴 Ola de calor      70.1/100  red (vermelho)
🟠 Inundación        62.3/100  amber (âmbar)
🟠 Vendaval          42.2/100  amber (âmbar)
🟠 Sequía            40.4/100  amber (âmbar)
overall: 63.6/100 — amber (âmbar)
1. [heat] Abra puntos de refresco y visite hoy a personas mayores y vulnerables
2. [heat] Suspenda el esfuerzo al aire libre en el pico de calor; garantice agua y sombra a quienes trabajan en la calle
3. [flood] Inspeccione desagües y guarde documentos y medicamentos en una bolsa impermeable
4. [wind] Pode ramas riesgosas y revise toldos y antenas
5. [drought] Reduzca usos no esenciales de agua y vigile los embalses
Estimación local de prevención — no es una alerta oficial. En una emergencia, contacte a defensa civil, bomberos u organismos oficiales.
```

![print](assets/print.png)

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Requiere Go 1.22+ (solo biblioteca estándar, cero dependencias).

```bash
./bin/ara1018 demo                      # demo determinista
./bin/ara1018 demo --lang es            # demo en español (--lang en|pt|es)
./bin/ara1018 assess exemplo/cenario.json   # evalúa un escenario JSON (salida JSON)
./bin/ara1018 grafico assets/grafico.svg    # regenera el gráfico SVG
./bin/ara1018 serve                     # interfaz web en http://127.0.0.1:10180
./bin/ara1018 --version
make check                              # vet + pruebas + diff del gráfico + demo + assess
```

JSON del escenario (`exemplo/cenario.json`):

```json
{"heat_c": 38.5, "rain_mm_24h": 92, "wind_kmh": 68, "dry_days": 21, "vulnerable_pct": 34, "drainage": "poor"}
```

`drainage` acepta `"good" | "regular" | "poor"` o un número de calidad de
0 a 100.

## API (127.0.0.1:10180)

- `GET /api/health` → `{"ok":true,"agente":"ara1018","porta":10180}`
- `GET /api/demo?lang=en|pt|es` → evaluación completa de la demo
- `POST /api/assess` con el JSON del escenario (`"lang"` opcional) → peligros
  con puntuaciones/niveles, `overall_score`, `level`/`nivel`, `actions`
  priorizadas

## Pruebas

```bash
make test   # go vet + go test ./... -count=1
```

Las pruebas cubren el núcleo de puntuación (cada peligro puede llegar a rojo
solo, día tranquilo verde, efectos de drenaje/vulnerabilidad, validación),
la API y la página, y la regla trilingüe (tres diccionarios i18n con claves
equivalentes, tres README enlazados).

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:10180`, sin red
externa, sin CDN, sin telemetría, sin cuentas. Su escenario nunca sale de su
máquina.

## Límites honestos

Esto es una **estimación local de prevención con heurísticas simples y
transparentes — no es una alerta oficial ni un pronóstico**. Usa solo los
números que usted escribe; no lee servicios meteorológicos, sensores ni
boletines oficiales. Los umbrales (verde < 35, ámbar 35–64, rojo ≥ 65) son
un punto de partida para la prevención barrial, no sustituyen la orientación
oficial. **En una emergencia, contacte a defensa civil, bomberos u organismos
oficiales** y siga sus indicaciones.

## Licencia

MIT © 2026 allyxzs — vea [LICENSE](LICENSE).
