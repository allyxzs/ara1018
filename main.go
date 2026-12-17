package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

const versao = "1.0.0"
const portaPadrao = 10180

const ajuda = `ARA 1018 — Urban Climate Guardian / Guardião de Clima Urbano
Protects and prevents risks in urban climate: heat wave, flooding,
windstorm and drought scored with traffic lights and a prevention checklist.

Usage:
  ara1018 demo [--lang en|pt|es]       deterministic offline demo
  ara1018 assess exemplo/cenario.json [--lang en|pt|es]
                                       assess a scenario JSON file
  ara1018 grafico [file]               SVG risk chart of the demo
                                       (default: assets/grafico.svg)
  ara1018 serve [port]                 web UI at http://127.0.0.1:10180
  ara1018 --version                    show version
  ara1018 help                         this help

Scenario JSON: {"heat_c":38.5,"rain_mm_24h":92,"wind_kmh":68,
"dry_days":21,"vulnerable_pct":34,"drainage":"poor"}
drainage: "good" | "regular" | "poor" (or 0-100 quality number).

Local and private: no external network, no telemetry. This is a local
prevention estimate, NOT an official alert. In an emergency, contact
civil defense, firefighters or official agencies.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	lang, rest := extractLang(args[1:])
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v", "version":
		fmt.Printf("ARA 1018 Urban Climate Guardian %s\n", versao)
	case "demo":
		s := demoScenario()
		s.Lang = lang
		a, err := Assess(s)
		if err != nil {
			falhar(err)
		}
		printAssessment(a)
	case "assess", "avaliar":
		if len(rest) != 1 {
			fmt.Fprintln(os.Stderr, "error: inform the scenario file (e.g. exemplo/cenario.json)")
			os.Exit(2)
		}
		dados, err := os.ReadFile(rest[0])
		if err != nil {
			falhar(err)
		}
		var s Scenario
		if err := json.Unmarshal(dados, &s); err != nil {
			falhar(fmt.Errorf("invalid scenario JSON: %w", err))
		}
		if lang != "" {
			s.Lang = lang
		}
		a, err := Assess(s)
		if err != nil {
			falhar(err)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(a)
	case "grafico", "chart":
		destino := "assets/grafico.svg"
		if len(rest) > 0 {
			destino = rest[0]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("chart written to %s\n", destino)
	case "serve", "servir":
		porta := portaPadrao
		if len(rest) > 0 {
			var p int
			if _, err := fmt.Sscanf(rest[0], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "error: invalid port:", rest[0])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func extractLang(args []string) (string, []string) {
	lang := ""
	var rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--lang" && i+1 < len(args):
			lang = normLang(args[i+1])
			i++
		case strings.HasPrefix(a, "--lang="):
			lang = normLang(strings.TrimPrefix(a, "--lang="))
		default:
			rest = append(rest, a)
		}
	}
	return lang, rest
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

var demoTitles = map[string]string{
	"en": "ARA 1018 — Urban Climate Guardian · deterministic demo (fictional neighbourhood, reference date 2026-12-17)",
	"pt": "ARA 1018 — Guardião de Clima Urbano · demo determinística (bairro fictício, data de referência 2026-12-17)",
	"es": "ARA 1018 — Guardián del Clima Urbano · demo determinista (barrio ficticio, fecha de referencia 2026-12-17)",
}

func printAssessment(a Assessment) {
	fmt.Println(demoTitles[a.Lang])
	s := a.Scenario
	fmt.Printf("heat_c=%.1f rain_mm_24h=%.0f wind_kmh=%.0f dry_days=%.0f vulnerable_pct=%.0f drainage=%s\n",
		s.HeatC, s.RainMM24h, s.WindKmh, s.DryDays, s.VulnerablePct, drainageLabel(s.Drainage))
	for _, h := range a.Hazards {
		fmt.Printf("%s %-16s %5.1f/100  %s (%s)\n", h.Signal, h.Label, h.Score, h.Level, h.Nivel)
	}
	fmt.Printf("overall: %.1f/100 — %s (%s)\n", a.Overall, a.Level, a.Nivel)
	for _, act := range a.Actions {
		fmt.Printf("%d. [%s] %s\n", act.Priority, act.Hazard, act.Text)
	}
	fmt.Println(a.Note)
}

func drainageLabel(d Drainage) string {
	b, _ := d.MarshalJSON()
	return strings.Trim(string(b), `"`)
}
