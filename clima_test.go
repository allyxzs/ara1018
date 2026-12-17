package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemoDeterministicAndRed(t *testing.T) {
	a, err := Assess(demoScenario())
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Assess(demoScenario())
	if a.Overall != b.Overall || len(a.Hazards) != 4 {
		t.Fatalf("demo not deterministic: %+v vs %+v", a, b)
	}
	if a.Level != "amber" || a.Nivel != "âmbar" || a.Overall != 63.6 {
		t.Fatalf("demo should be amber/âmbar 63.6, got %s/%s overall %.1f", a.Level, a.Nivel, a.Overall)
	}
	// heat and flood are the top hazards in the demo
	if a.Hazards[0].Level != "red" || a.Hazards[1].Score < 35 {
		t.Fatalf("unexpected hazard levels: %+v", a.Hazards)
	}
	if len(a.Actions) < 3 || a.Actions[0].Priority != 1 {
		t.Fatalf("actions not prioritised: %+v", a.Actions)
	}
	for i, act := range a.Actions {
		if act.Priority != i+1 {
			t.Fatalf("priority sequence broken: %+v", a.Actions)
		}
	}
}

func TestCalmDayIsGreen(t *testing.T) {
	a, err := Assess(Scenario{HeatC: 27, RainMM24h: 4, WindKmh: 18, DryDays: 3, VulnerablePct: 12, Drainage: Drainage{90}})
	if err != nil {
		t.Fatal(err)
	}
	if a.Level != "green" || a.Nivel != "verde" || len(a.Actions) != 1 || a.Actions[0].Code != "routine" {
		t.Fatalf("calm day should be green with routine action: %+v", a)
	}
}

func TestEachHazardCanGoRedAlone(t *testing.T) {
	cases := map[string]Scenario{
		"heat":    {HeatC: 43, Drainage: Drainage{90}},
		"flood":   {RainMM24h: 180, Drainage: Drainage{10}, VulnerablePct: 50},
		"wind":    {WindKmh: 130, Drainage: Drainage{90}},
		"drought": {DryDays: 80, HeatC: 36, Drainage: Drainage{90}},
	}
	for key, s := range cases {
		a, err := Assess(s)
		if err != nil {
			t.Fatal(err)
		}
		for _, h := range a.Hazards {
			if h.Key == key && h.Level != "red" {
				t.Errorf("%s should be red, got %.1f %s", key, h.Score, h.Level)
			}
		}
	}
}

func TestDrainageAndVulnerabilityMatter(t *testing.T) {
	base := Scenario{RainMM24h: 80, Drainage: Drainage{90}}
	poor := base
	poor.Drainage = Drainage{10}
	poor.VulnerablePct = 60
	a, _ := Assess(base)
	b, _ := Assess(poor)
	if b.Hazards[1].Score <= a.Hazards[1].Score {
		t.Fatalf("poor drainage+vulnerability should raise flood score: %.1f vs %.1f", b.Hazards[1].Score, a.Hazards[1].Score)
	}
}

func TestScenarioJSONFormsAndValidation(t *testing.T) {
	var s Scenario
	if err := json.Unmarshal([]byte(`{"heat_c":38.5,"rain_mm_24h":92,"wind_kmh":68,"dry_days":21,"vulnerable_pct":34,"drainage":"poor"}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.Drainage.Quality != 20 {
		t.Fatalf("poor drainage quality = %v", s.Drainage.Quality)
	}
	var n Scenario
	if err := json.Unmarshal([]byte(`{"drainage":85}`), &n); err != nil || n.Drainage.Quality != 85 {
		t.Fatalf("numeric drainage: %v %+v", err, n)
	}
	if _, err := Assess(Scenario{HeatC: 99}); err == nil {
		t.Fatal("out-of-range heat should fail")
	}
	if err := json.Unmarshal([]byte(`{"drainage":"banana"}`), &s); err == nil {
		t.Fatal("unknown drainage should fail")
	}
}

func TestTrilingualCore(t *testing.T) {
	for _, lang := range []string{"en", "pt", "es"} {
		s := demoScenario()
		s.Lang = lang
		a, err := Assess(s)
		if err != nil {
			t.Fatal(err)
		}
		if a.Lang != lang || a.Note == "" || a.Hazards[0].Label == "" || len(a.Actions) == 0 || a.Actions[0].Text == "" {
			t.Fatalf("lang %s incomplete: %+v", lang, a)
		}
	}
	// labels differ across languages
	en, _ := Assess(demoScenario())
	pts := demoScenario()
	pts.Lang = "pt"
	pt, _ := Assess(pts)
	if en.Hazards[0].Label == pt.Hazards[0].Label {
		t.Fatal("pt label should differ from en")
	}
}

func TestPageTrilingualDictionaries(t *testing.T) {
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage", "ara1018-lang", `document.documentElement.lang`, "flex-wrap", "minmax"} {
		if !strings.Contains(paginaHTML, want) {
			t.Errorf("page missing %q", want)
		}
	}
	// extract i18n dictionaries and compare key sets
	re := regexp.MustCompile(`(?s)\n(en|pt|es):\{(.*?)\}`)
	matches := re.FindAllStringSubmatch(paginaHTML, -1)
	if len(matches) != 3 {
		t.Fatalf("expected 3 dictionaries, found %d", len(matches))
	}
	keyRe := regexp.MustCompile(`([A-Za-z]+):"`)
	sets := map[string]map[string]bool{}
	for _, m := range matches {
		set := map[string]bool{}
		for _, k := range keyRe.FindAllStringSubmatch(m[2], -1) {
			set[k[1]] = true
		}
		sets[m[1]] = set
	}
	for lang, set := range sets {
		if len(set) != len(sets["en"]) {
			t.Errorf("dictionary %s has %d keys, en has %d", lang, len(set), len(sets["en"]))
		}
		for k := range sets["en"] {
			if !set[k] {
				t.Errorf("dictionary %s missing key %s", lang, k)
			}
		}
	}
}

func TestReadmesTrilingualLinked(t *testing.T) {
	files := map[string][]string{
		"README.md":       {"README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "10180"},
		"README.pt-BR.md": {"README.md", "README.es.md", "assets/demo.gif", "defesa civil"},
		"README.es.md":    {"README.md", "README.pt-BR.md", "assets/demo.gif", "defensa civil"},
	}
	for f, wants := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("missing %s: %v", f, err)
		}
		for _, w := range wants {
			if !strings.Contains(string(data), w) {
				t.Errorf("%s missing %q", f, w)
			}
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "<svg") {
		t.Fatal("grafico not deterministic svg")
	}
}
