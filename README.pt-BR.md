# ARA 1018 — Guardião de Clima Urbano

[English](README.md) · **Português** · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo do ARA 1018">

> **A matriz de riscos de defesa civil do seu bairro** — onda de calor,
> enchente, vendaval e seca pontuados com semáforos, mais um checklist de
> prevenção priorizado. Local, privado, trilíngue (EN/PT/ES).

## O que faz

Você descreve um cenário urbano — calor (°C), chuva em 24 h (mm), vento
(km/h), dias secos, percentual de pessoas vulneráveis e qualidade da
drenagem — e o ARA 1018 pontua quatro perigos de 0 a 100, cada um com
semáforo verde/âmbar/vermelho, uma pontuação geral (60% do pior perigo +
40% da média) e ações de prevenção em ordem de prioridade. Drenagem ruim e
vulnerabilidade elevam a enchente; vulnerabilidade eleva a exposição ao
calor; a seca combina dias secos com estresse térmico.

A página é um painel escuro de defesa civil (acento vermelho/âmbar, cartões
de vidro) cujo herói é a matriz de riscos com semáforos ao lado do checklist
de prevenção. Interface completa em inglês (padrão), português e espanhol,
com seletor EN/PT/ES visível e preferência salva em `localStorage`.

## Saída real da demo

`./bin/ara1018 demo --lang pt` (determinística, offline, bairro fictício,
data de referência 2026-12-17):

```text
ARA 1018 — Guardião de Clima Urbano · demo determinística (bairro fictício, data de referência 2026-12-17)
heat_c=38.5 rain_mm_24h=92 wind_kmh=68 dry_days=21 vulnerable_pct=34 drainage=poor
🔴 Onda de calor     70.1/100  red (vermelho)
🟠 Enchente          62.3/100  amber (âmbar)
🟠 Vendaval          42.2/100  amber (âmbar)
🟠 Seca              40.4/100  amber (âmbar)
overall: 63.6/100 — amber (âmbar)
1. [heat] Abra pontos de resfriamento e visite idosos e vizinhos vulneráveis hoje
2. [heat] Suspenda esforço ao ar livre no pico do calor; garanta água e sombra a quem trabalha na rua
3. [flood] Inspecione bueiros e deixe documentos e remédios numa bolsa impermeável
4. [wind] Pode galhos de risco e confira toldos e antenas
5. [drought] Reduza usos não essenciais de água e acompanhe os reservatórios
Estimativa local de prevenção — não é alerta oficial. Em emergência, procure a defesa civil, os bombeiros ou órgãos oficiais.
```

![print](assets/print.png)

![gráfico](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```bash
./bin/ara1018 demo                      # demo determinística
./bin/ara1018 demo --lang pt            # demo em português (--lang en|pt|es)
./bin/ara1018 assess exemplo/cenario.json   # avalia um cenário JSON (saída JSON)
./bin/ara1018 grafico assets/grafico.svg    # regenera o gráfico SVG
./bin/ara1018 serve                     # interface web em http://127.0.0.1:10180
./bin/ara1018 --version
make check                              # vet + testes + diff do gráfico + demo + assess
```

JSON do cenário (`exemplo/cenario.json`):

```json
{"heat_c": 38.5, "rain_mm_24h": 92, "wind_kmh": 68, "dry_days": 21, "vulnerable_pct": 34, "drainage": "poor"}
```

`drainage` aceita `"good" | "regular" | "poor"` ou um número de qualidade
de 0 a 100.

## API (127.0.0.1:10180)

- `GET /api/health` → `{"ok":true,"agente":"ara1018","porta":10180}`
- `GET /api/demo?lang=en|pt|es` → avaliação completa da demo
- `POST /api/assess` com o JSON do cenário (`"lang"` opcional) → perigos com
  pontuações/níveis, `overall_score`, `level`/`nivel`, `actions` priorizadas

## Testes

```bash
make test   # go vet + go test ./... -count=1
```

Os testes cobrem o núcleo de pontuação (cada perigo pode ficar vermelho
sozinho, dia calmo verde, efeitos de drenagem/vulnerabilidade, validação), a
API e a página, e a regra trilíngue (três dicionários i18n com chaves
equivalentes, três READMEs linkados).

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:10180`, sem rede
externa, sem CDN, sem telemetria, sem contas. Seu cenário nunca sai da sua
máquina.

## Limites honestos

Isto é uma **estimativa local de prevenção com heurísticas simples e
transparentes — não é alerta oficial nem previsão do tempo**. Usa só os
números que você digita; não lê serviços de meteorologia, sensores nem
boletins oficiais. Os limiares (verde < 35, âmbar 35–64, vermelho ≥ 65) são
um ponto de partida para prevenção no bairro, não substituem orientação
oficial. **Em emergência, procure a defesa civil, os bombeiros ou órgãos
oficiais** e siga as orientações deles.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
