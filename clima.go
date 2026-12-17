package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Scenario is the input describing an urban climate situation.
type Scenario struct {
	HeatC         float64  `json:"heat_c"`
	RainMM24h     float64  `json:"rain_mm_24h"`
	WindKmh       float64  `json:"wind_kmh"`
	DryDays       float64  `json:"dry_days"`
	VulnerablePct float64  `json:"vulnerable_pct"`
	Drainage      Drainage `json:"drainage"`
	Lang          string   `json:"lang,omitempty"`
}

// Drainage accepts "good"|"regular"|"poor" (also pt/es words) or a 0-100
// quality number (100 = excellent drainage).
type Drainage struct{ Quality float64 } // 0..100, higher is better

func (d *Drainage) UnmarshalJSON(b []byte) error {
	var num float64
	if err := json.Unmarshal(b, &num); err == nil {
		d.Quality = num
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("drainage must be a string or a number")
	}
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "good", "boa", "bom", "buena", "bueno", "excellent", "excelente":
		d.Quality = 90
	case "regular", "fair", "media", "média", "medio":
		d.Quality = 55
	case "poor", "ruim", "mala", "malo", "bad", "precaria", "precária":
		d.Quality = 20
	case "":
		d.Quality = 55
	default:
		return fmt.Errorf("unknown drainage value %q (use good, regular or poor)", s)
	}
	return nil
}
func (d Drainage) MarshalJSON() ([]byte, error) {
	label := "regular"
	if d.Quality >= 75 {
		label = "good"
	} else if d.Quality < 40 {
		label = "poor"
	}
	return json.Marshal(label)
}

type Hazard struct {
	Key    string  `json:"key"`
	Label  string  `json:"label"`
	Score  float64 `json:"score"`
	Level  string  `json:"level"` // green|amber|red
	Nivel  string  `json:"nivel"` // verde|âmbar|vermelho
	Signal string  `json:"signal"`
}

type Action struct {
	Priority int    `json:"priority"`
	Hazard   string `json:"hazard"`
	Code     string `json:"code"`
	Text     string `json:"text"`
}

type Assessment struct {
	Scenario Scenario `json:"scenario"`
	Hazards  []Hazard `json:"hazards"`
	Overall  float64  `json:"overall_score"`
	Level    string   `json:"level"`
	Nivel    string   `json:"nivel"`
	Actions  []Action `json:"actions"`
	Lang     string   `json:"lang"`
	Note     string   `json:"note"`
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
func round1(v float64) float64        { return math.Round(v*10) / 10 }

func levelOf(score float64) (string, string, string) {
	switch {
	case score >= 65:
		return "red", "vermelho", "🔴"
	case score >= 35:
		return "amber", "âmbar", "🟠"
	default:
		return "green", "verde", "🟢"
	}
}

func normLang(l string) string {
	switch strings.ToLower(strings.TrimSpace(l)) {
	case "pt", "pt-br", "português", "portugues":
		return "pt"
	case "es", "español", "espanol":
		return "es"
	default:
		return "en"
	}
}

var hazardLabels = map[string]map[string]string{
	"en": {"heat": "Heat wave", "flood": "Flooding", "wind": "Windstorm", "drought": "Drought"},
	"pt": {"heat": "Onda de calor", "flood": "Enchente", "wind": "Vendaval", "drought": "Seca"},
	"es": {"heat": "Ola de calor", "flood": "Inundación", "wind": "Vendaval", "drought": "Sequía"},
}

var notes = map[string]string{
	"en": "Local prevention estimate only — not an official alert. In an emergency, contact civil defense, firefighters or official agencies.",
	"pt": "Estimativa local de prevenção — não é alerta oficial. Em emergência, procure a defesa civil, os bombeiros ou órgãos oficiais.",
	"es": "Estimación local de prevención — no es una alerta oficial. En una emergencia, contacte a defensa civil, bomberos u organismos oficiales.",
}

// action texts: [hazard][level][lang]
var actionTexts = map[string]map[string]map[string][]string{
	"heat": {
		"red": {
			"en": {"Open cooling points and check on elderly and vulnerable neighbours today", "Suspend outdoor exertion at peak heat; guarantee water and shade for outdoor workers"},
			"pt": {"Abra pontos de resfriamento e visite idosos e vizinhos vulneráveis hoje", "Suspenda esforço ao ar livre no pico do calor; garanta água e sombra a quem trabalha na rua"},
			"es": {"Abra puntos de refresco y visite hoy a personas mayores y vulnerables", "Suspenda el esfuerzo al aire libre en el pico de calor; garantice agua y sombra a quienes trabajan en la calle"},
		},
		"amber": {
			"en": {"Hydrate, seek shade and watch for heat-exhaustion signs"},
			"pt": {"Hidrate-se, procure sombra e observe sinais de exaustão pelo calor"},
			"es": {"Hidrátese, busque sombra y observe señales de agotamiento por calor"},
		},
	},
	"flood": {
		"red": {
			"en": {"Clear drains and gutters now; move belongings and vehicles out of flood-prone streets", "Prepare evacuation routes to high ground and never cross flooded roads"},
			"pt": {"Limpe bueiros e calhas agora; retire pertences e veículos de ruas alagáveis", "Prepare rotas de evacuação para pontos altos e nunca atravesse ruas alagadas"},
			"es": {"Limpie desagües y canaletas ahora; retire pertenencias y vehículos de calles inundables", "Prepare rutas de evacuación a zonas altas y nunca cruce calles inundadas"},
		},
		"amber": {
			"en": {"Inspect drains, keep documents and medicines in a waterproof grab bag"},
			"pt": {"Inspecione bueiros e deixe documentos e remédios numa bolsa impermeável"},
			"es": {"Inspeccione desagües y guarde documentos y medicamentos en una bolsa impermeable"},
		},
	},
	"wind": {
		"red": {
			"en": {"Secure or remove loose objects, signs and roof tiles; avoid trees and power lines"},
			"pt": {"Fixe ou retire objetos soltos, placas e telhas; evite árvores e fios elétricos"},
			"es": {"Asegure o retire objetos sueltos, carteles y tejas; evite árboles y cables eléctricos"},
		},
		"amber": {
			"en": {"Trim risky branches and check awnings and antennas"},
			"pt": {"Pode galhos de risco e confira toldos e antenas"},
			"es": {"Pode ramas riesgosas y revise toldos y antenas"},
		},
	},
	"drought": {
		"red": {
			"en": {"Start water saving now: fix leaks, reuse water and protect stored reserves", "Watch for fire risk in dry vegetation; no burning"},
			"pt": {"Comece a economizar água agora: conserte vazamentos, reutilize e proteja reservas", "Atenção ao risco de fogo em vegetação seca; nada de queimadas"},
			"es": {"Empiece a ahorrar agua ahora: repare fugas, reutilice y proteja las reservas", "Atención al riesgo de incendio en vegetación seca; nada de quemas"},
		},
		"amber": {
			"en": {"Reduce non-essential water use and monitor reservoir levels"},
			"pt": {"Reduza usos não essenciais de água e acompanhe os reservatórios"},
			"es": {"Reduzca usos no esenciales de agua y vigile los embalses"},
		},
	},
}

var greenAction = map[string]string{
	"en": "Keep routine prevention: drains clear, water stored, shade and trees cared for",
	"pt": "Mantenha a prevenção de rotina: bueiros limpos, água reservada, sombra e árvores cuidadas",
	"es": "Mantenga la prevención de rutina: desagües limpios, agua reservada, sombra y árboles cuidados",
}

func validate(s Scenario) error {
	checks := []struct {
		name string
		v    float64
		lo   float64
		hi   float64
	}{
		{"heat_c", s.HeatC, -20, 60}, {"rain_mm_24h", s.RainMM24h, 0, 1000},
		{"wind_kmh", s.WindKmh, 0, 400}, {"dry_days", s.DryDays, 0, 3650},
		{"vulnerable_pct", s.VulnerablePct, 0, 100}, {"drainage", s.Drainage.Quality, 0, 100},
	}
	for _, c := range checks {
		if math.IsNaN(c.v) || c.v < c.lo || c.v > c.hi {
			return fmt.Errorf("%s out of range [%g, %g]: %g", c.name, c.lo, c.hi, c.v)
		}
	}
	return nil
}

// Assess scores the four urban hazards (0-100 each) and prioritises actions.
func Assess(s Scenario) (Assessment, error) {
	if err := validate(s); err != nil {
		return Assessment{}, err
	}
	lang := normLang(s.Lang)
	vuln := s.VulnerablePct / 100
	scores := map[string]float64{
		// 28°C -> 0, 42°C -> 100; vulnerability adds up to 10 points of exposure.
		"heat": clamp(clamp((s.HeatC-28)/14*100, 0, 100)*0.9+vuln*10*clamp((s.HeatC-28)/14, 0, 1), 0, 100),
		// Rain up to 70, poor drainage up to 20, vulnerability up to 10.
		"flood": clamp(clamp(s.RainMM24h/150, 0, 1)*70+(100-s.Drainage.Quality)/100*20*clamp(s.RainMM24h/60, 0, 1)+vuln*10*clamp(s.RainMM24h/60, 0, 1), 0, 100),
		// 30 km/h -> 0, 120 km/h -> 100.
		"wind": clamp((s.WindKmh-30)/90*100, 0, 100),
		// 60 dry days -> ~85, plus heat stress.
		"drought": clamp(clamp(s.DryDays/60, 0, 1)*85+clamp((s.HeatC-30)/12, 0, 1)*15, 0, 100),
	}
	order := []string{"heat", "flood", "wind", "drought"}
	hazards := make([]Hazard, 0, 4)
	sum, max := 0.0, 0.0
	for _, k := range order {
		sc := round1(scores[k])
		lv, nv, sig := levelOf(sc)
		hazards = append(hazards, Hazard{Key: k, Label: hazardLabels[lang][k], Score: sc, Level: lv, Nivel: nv, Signal: sig})
		sum += sc
		max = math.Max(max, sc)
	}
	overall := round1(0.6*max + 0.4*(sum/4))
	lv, nv, _ := levelOf(overall)

	ranked := append([]Hazard(nil), hazards...)
	sort.SliceStable(ranked, func(i, j int) bool { return ranked[i].Score > ranked[j].Score })
	var actions []Action
	for _, h := range ranked {
		if h.Level == "green" {
			continue
		}
		for _, txt := range actionTexts[h.Key][h.Level][lang] {
			actions = append(actions, Action{Priority: len(actions) + 1, Hazard: h.Key, Code: h.Key + "_" + h.Level, Text: txt})
		}
	}
	if len(actions) == 0 {
		actions = []Action{{Priority: 1, Hazard: "general", Code: "routine", Text: greenAction[lang]}}
	}
	s.Lang = lang
	return Assessment{Scenario: s, Hazards: hazards, Overall: overall, Level: lv, Nivel: nv, Actions: actions, Lang: lang, Note: notes[lang]}, nil
}

func demoScenario() Scenario {
	return Scenario{HeatC: 38.5, RainMM24h: 92, WindKmh: 68, DryDays: 21, VulnerablePct: 34, Drainage: Drainage{Quality: 20}}
}
