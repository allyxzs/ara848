// Núcleo do ARA 848 — Restauração de Fotos.
//
// Entrada: descrição JSON de uma foto antiga (título, ano, dimensões,
// desbotamento, contraste restante e lista de danos com tipo, gravidade
// 1–5, área afetada % e posição). Saída: análise de dano, plano de
// restauração em etapas ordenadas (com tempo estimado e risco), nota de
// recuperabilidade e SVG antes/depois procedural e determinístico.
// Só biblioteca padrão; nada sai da máquina.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

type Dano struct {
	Tipo      string  `json:"tipo"`      // risco | mancha | dobra | rasgo | mofo | desbotado | poeira
	Gravidade int     `json:"gravidade"` // 1..5
	AreaPct   float64 `json:"area_pct"`
	X         float64 `json:"x"` // 0..1
	Y         float64 `json:"y"`
}

type Foto struct {
	Titulo       string  `json:"titulo"`
	Ano          int     `json:"ano"`
	LarguraCm    float64 `json:"largura_cm"`
	AlturaCm     float64 `json:"altura_cm"`
	DesbotadoPct float64 `json:"desbotado_pct"`
	ContrastePct float64 `json:"contraste_pct"` // contraste restante 0..100
	Danos        []Dano  `json:"danos"`
}

var tiposDano = map[string]struct {
	Rotulo   string
	Tecnica  string
	MinPorCm float64 // minutos por cm² afetado, gravidade 3
	Risco    string
}{
	"risco":     {"Riscos e arranhões", "inpainting digital guiado pela textura vizinha", 0.9, "baixo"},
	"mancha":    {"Manchas (água/café/foxing)", "correção local de cor + reconstrução de textura", 1.4, "médio"},
	"dobra":     {"Dobras e vincos", "alisamento digital da linha do vinco + luz rasante de conferência", 1.1, "médio"},
	"rasgo":     {"Rasgos e partes faltantes", "reconstrução por simetria/contexto, marcando o que é inferência", 2.2, "alto"},
	"mofo":      {"Mofo e fungos", "limpeza seca com máscara e luvas ANTES de digitalizar; depois remoção digital", 1.8, "alto (saúde)"},
	"desbotado": {"Desbotamento de cor/tom", "recuperação de ponto preto/branco e reequilíbrio de canais", 0.5, "baixo"},
	"poeira":    {"Poeira e sujeira de superfície", "soprador + pincel macio antes do scan; clone pontual depois", 0.4, "baixo"},
}

func (f *Foto) validar() error {
	if strings.TrimSpace(f.Titulo) == "" {
		return fmt.Errorf("foto sem título")
	}
	if f.LarguraCm <= 0 || f.AlturaCm <= 0 {
		return fmt.Errorf("dimensões inválidas: %.1f×%.1f cm", f.LarguraCm, f.AlturaCm)
	}
	if f.DesbotadoPct < 0 || f.DesbotadoPct > 100 || f.ContrastePct < 0 || f.ContrastePct > 100 {
		return fmt.Errorf("desbotado/contraste fora de 0..100")
	}
	for i, d := range f.Danos {
		if _, ok := tiposDano[d.Tipo]; !ok {
			return fmt.Errorf("dano %d: tipo desconhecido %q (use risco, mancha, dobra, rasgo, mofo, desbotado, poeira)", i+1, d.Tipo)
		}
		if d.Gravidade < 1 || d.Gravidade > 5 {
			return fmt.Errorf("dano %d (%s): gravidade %d fora de 1..5", i+1, d.Tipo, d.Gravidade)
		}
		if d.AreaPct < 0 || d.AreaPct > 100 {
			return fmt.Errorf("dano %d (%s): área %.1f%% fora de 0..100", i+1, d.Tipo, d.AreaPct)
		}
	}
	return nil
}

func FotoDeJSON(dados []byte) (Foto, error) {
	var f Foto
	if err := json.Unmarshal(dados, &f); err != nil {
		return f, fmt.Errorf("JSON inválido: %w", err)
	}
	if f.ContrastePct == 0 {
		f.ContrastePct = 100 - f.DesbotadoPct
	}
	return f, f.validar()
}

type Etapa struct {
	Ordem   int     `json:"ordem"`
	Nome    string  `json:"nome"`
	Detalhe string  `json:"detalhe"`
	Minutos float64 `json:"minutos"`
	Risco   string  `json:"risco"`
}

type Analise struct {
	AreaAfetadaPct   float64        `json:"area_afetada_pct"`
	GravidadeMedia   float64        `json:"gravidade_media"`
	PorTipo          map[string]int `json:"por_tipo"`
	Recuperabilidade float64        `json:"recuperabilidade"` // 0..100
	Veredito         string         `json:"veredito"`
	TempoTotalMin    float64        `json:"tempo_total_min"`
	Plano            []Etapa        `json:"plano"`
	Avisos           []string       `json:"avisos"`
}

func analisar(f Foto) Analise {
	areaTotal := f.LarguraCm * f.AlturaCm
	porTipo := map[string]int{}
	areaAfetada, somaGrav := 0.0, 0.0
	temMofo, temRasgo := false, false
	// tempo por tipo, somando danos do mesmo tipo
	tempoTipo := map[string]float64{}
	for _, d := range f.Danos {
		porTipo[d.Tipo]++
		if d.Tipo != "desbotado" { // desbotamento é global, já entra à parte
			areaAfetada += d.AreaPct
		}
		somaGrav += float64(d.Gravidade)
		info := tiposDano[d.Tipo]
		cm2 := areaTotal * d.AreaPct / 100
		tempoTipo[d.Tipo] += cm2 * info.MinPorCm * (0.6 + 0.2*float64(d.Gravidade))
		if d.Tipo == "mofo" {
			temMofo = true
		}
		if d.Tipo == "rasgo" {
			temRasgo = true
		}
	}
	if areaAfetada > 100 {
		areaAfetada = 100
	}
	gravMedia := 0.0
	if len(f.Danos) > 0 {
		gravMedia = somaGrav / float64(len(f.Danos))
	}
	// Recuperabilidade: parte de 100 e desconta área×gravidade,
	// desbotamento e perda de contraste.
	rec := 100 - areaAfetada*0.55*(0.5+gravMedia/5) - f.DesbotadoPct*0.25 - (100-f.ContrastePct)*0.15
	rec = math.Max(2, math.Min(99, rec))
	veredito := "recuperação excelente — dano leve e localizado"
	switch {
	case rec < 35:
		veredito = "recuperação parcial — preserve o original e documente cada inferência"
	case rec < 60:
		veredito = "recuperação boa com reconstruções pontuais"
	case rec < 85:
		veredito = "recuperação muito boa — dano tratável sem inventar conteúdo"
	}

	plano := []Etapa{}
	ordem := 1
	add := func(nome, detalhe string, minutos float64, risco string) {
		plano = append(plano, Etapa{ordem, nome, detalhe, math.Round(minutos*10) / 10, risco})
		ordem++
	}
	if temMofo {
		add("Isolamento e limpeza seca", "máscara, luvas e pincel macio longe de outras fotos; mofo ativo contamina o acervo", 20, "alto (saúde)")
	}
	add("Digitalização de preservação", fmt.Sprintf("scan a 600 dpi (%.0f×%.0f px) em TIFF, sem correções automáticas — este é o master intocável",
		f.LarguraCm/2.54*600, f.AlturaCm/2.54*600), 10, "baixo")
	add("Cópia de trabalho", "toda restauração acontece numa cópia; o master nunca é editado", 2, "baixo")
	if f.DesbotadoPct >= 5 || f.ContrastePct < 95 {
		add("Recuperação de tom", fmt.Sprintf("ponto preto/branco e reequilíbrio de canais (desbotado %.0f%%, contraste restante %.0f%%)",
			f.DesbotadoPct, f.ContrastePct), 15+f.DesbotadoPct*0.3, "baixo")
	}
	// etapas por tipo, da maior área para a menor
	tipos := make([]string, 0, len(tempoTipo))
	for t := range tempoTipo {
		if t != "desbotado" { // já coberto pela recuperação de tom
			tipos = append(tipos, t)
		}
	}
	areaTipo := map[string]float64{}
	for _, d := range f.Danos {
		areaTipo[d.Tipo] += d.AreaPct
	}
	sort.Slice(tipos, func(i, j int) bool {
		if areaTipo[tipos[i]] != areaTipo[tipos[j]] {
			return areaTipo[tipos[i]] > areaTipo[tipos[j]]
		}
		return tipos[i] < tipos[j]
	})
	for _, t := range tipos {
		info := tiposDano[t]
		add(info.Rotulo, fmt.Sprintf("%d ocorrência(s), %.1f%% da foto — %s", porTipo[t], areaTipo[t], info.Tecnica),
			math.Max(5, tempoTipo[t]), info.Risco)
	}
	add("Nitidez e grão", "sharpen suave de saída e grão fino para disfarçar áreas reconstruídas", 8, "baixo")
	add("Arquivamento", "master TIFF + restaurada TIFF + JPEG de acesso, com esta ficha junto", 5, "baixo")

	tempo := 0.0
	for _, e := range plano {
		tempo += e.Minutos
	}
	avisos := []string{"Nunca restaure o original físico com produtos caseiros; o plano é digital, sobre a cópia."}
	if temMofo {
		avisos = append(avisos, "Mofo: se houver cheiro forte ou colônia extensa, procure um conservador — esporos fazem mal à saúde.")
	}
	if temRasgo {
		avisos = append(avisos, "Partes reconstruídas são inferência: anote na ficha o que foi inventado para não virar 'fato' de família.")
	}
	if f.Ano > 0 && f.Ano < 1950 {
		avisos = append(avisos, fmt.Sprintf("Foto de %d: emulsão antiga é frágil — manuseie pelas bordas, com luvas de algodão.", f.Ano))
	}
	return Analise{
		AreaAfetadaPct:   math.Round(areaAfetada*10) / 10,
		GravidadeMedia:   math.Round(gravMedia*100) / 100,
		PorTipo:          porTipo,
		Recuperabilidade: math.Round(rec*10) / 10,
		Veredito:         veredito,
		TempoTotalMin:    math.Round(tempo*10) / 10,
		Plano:            plano,
		Avisos:           avisos,
	}
}

func relatorio(f Foto) string {
	a := analisar(f)
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 848 · Restauração de Fotos — %s", f.Titulo)
	if f.Ano > 0 {
		fmt.Fprintf(&b, " (%d)", f.Ano)
	}
	fmt.Fprintf(&b, "\n%.1f×%.1f cm · desbotado %.0f%% · contraste restante %.0f%%\n",
		f.LarguraCm, f.AlturaCm, f.DesbotadoPct, f.ContrastePct)
	fmt.Fprintf(&b, "danos: %d (área afetada %.1f%%, gravidade média %.2f)\n",
		len(f.Danos), a.AreaAfetadaPct, a.GravidadeMedia)
	tipos := make([]string, 0, len(a.PorTipo))
	for t := range a.PorTipo {
		tipos = append(tipos, t)
	}
	sort.Strings(tipos)
	for _, t := range tipos {
		fmt.Fprintf(&b, "  %-10s ×%d\n", t, a.PorTipo[t])
	}
	fmt.Fprintf(&b, "\nrecuperabilidade: %.1f/100 — %s\ntempo total estimado: %.0f min\n\nplano de restauração:\n",
		a.Recuperabilidade, a.Veredito, a.TempoTotalMin)
	for _, e := range a.Plano {
		fmt.Fprintf(&b, " %d. %s (%.0f min, risco %s)\n    %s\n", e.Ordem, e.Nome, e.Minutos, e.Risco, e.Detalhe)
	}
	b.WriteString("\navisos:\n")
	for _, av := range a.Avisos {
		fmt.Fprintf(&b, " - %s\n", av)
	}
	return b.String()
}

// --- antes/depois procedural ---

// cena base (retrato de família no quintal) em duas paletas
func cenaSVG(dx float64, restaurada bool, f Foto) string {
	pal := map[string]string{ // antiga: sépia desbotado
		"ceu": "#d8c8a8", "casa": "#b89a78", "telhado": "#8a6a52", "arvore": "#9a9a72",
		"chao": "#c4ac84", "pele": "#c8a888", "roupa1": "#a88878", "roupa2": "#8a8a8a", "sol": "#e8d8a8",
	}
	if restaurada {
		pal = map[string]string{
			"ceu": "#7fb2d9", "casa": "#f2e3c2", "telhado": "#b0533a", "arvore": "#4a7c43",
			"chao": "#7a9a52", "pele": "#c98a5e", "roupa1": "#b03a3a", "roupa2": "#2e5a8e", "sol": "#f6d365",
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<g transform=\"translate(%.0f,0)\">\n", dx)
	fmt.Fprintf(&b, "<rect x=\"0\" y=\"0\" width=\"320\" height=\"240\" fill=\"%s\"/>\n", pal["ceu"])
	fmt.Fprintf(&b, "<circle cx=\"272\" cy=\"40\" r=\"20\" fill=\"%s\"/>\n", pal["sol"])
	fmt.Fprintf(&b, "<rect x=\"36\" y=\"96\" width=\"120\" height=\"84\" fill=\"%s\"/>\n", pal["casa"])
	fmt.Fprintf(&b, "<polygon points=\"28,98 96,58 164,98\" fill=\"%s\"/>\n", pal["telhado"])
	fmt.Fprintf(&b, "<rect x=\"82\" y=\"128\" width=\"28\" height=\"52\" fill=\"%s\"/>\n", pal["telhado"])
	fmt.Fprintf(&b, "<circle cx=\"248\" cy=\"104\" r=\"38\" fill=\"%s\"/>\n", pal["arvore"])
	fmt.Fprintf(&b, "<rect x=\"242\" y=\"132\" width=\"12\" height=\"48\" fill=\"#6a4a32\"/>\n")
	fmt.Fprintf(&b, "<rect x=\"0\" y=\"180\" width=\"320\" height=\"60\" fill=\"%s\"/>\n", pal["chao"])
	// duas pessoas
	for i, roupa := range []string{pal["roupa1"], pal["roupa2"]} {
		cx := 196 + i*44
		fmt.Fprintf(&b, "<circle cx=\"%d\" cy=\"150\" r=\"12\" fill=\"%s\"/>\n", cx, pal["pele"])
		fmt.Fprintf(&b, "<rect x=\"%d\" y=\"162\" width=\"26\" height=\"42\" rx=\"7\" fill=\"%s\"/>\n", cx-13, roupa)
	}
	if !restaurada {
		// danos desenhados nas posições declaradas
		for i, d := range f.Danos {
			x, y := d.X*320, d.Y*240
			if d.X == 0 && d.Y == 0 { // posição determinística se não declarada
				x = float64((i*67)%280 + 20)
				y = float64((i*43)%200 + 20)
			}
			r := 6 + float64(d.Gravidade)*4 + d.AreaPct
			switch d.Tipo {
			case "risco":
				fmt.Fprintf(&b, "<line x1=\"%.0f\" y1=\"%.0f\" x2=\"%.0f\" y2=\"%.0f\" stroke=\"#f4ecd8\" stroke-width=\"2\" opacity=\"0.9\"/>\n",
					x-r, y+r*0.6, x+r, y-r*0.6)
			case "mancha", "mofo":
				cor := "#a8763e"
				if d.Tipo == "mofo" {
					cor = "#5a6a4a"
				}
				fmt.Fprintf(&b, "<circle cx=\"%.0f\" cy=\"%.0f\" r=\"%.0f\" fill=\"%s\" opacity=\"0.45\"/>\n", x, y, r, cor)
				fmt.Fprintf(&b, "<circle cx=\"%.0f\" cy=\"%.0f\" r=\"%.0f\" fill=\"%s\" opacity=\"0.35\"/>\n", x+r*0.7, y+r*0.4, r*0.55, cor)
			case "dobra":
				fmt.Fprintf(&b, "<line x1=\"%.0f\" y1=\"0\" x2=\"%.0f\" y2=\"240\" stroke=\"#f4ecd8\" stroke-width=\"3\" opacity=\"0.7\"/>\n", x, x+14)
			case "rasgo":
				fmt.Fprintf(&b, "<polygon points=\"%.0f,%.0f %.0f,%.0f %.0f,%.0f\" fill=\"#efe6d0\" stroke=\"#b8a888\"/>\n",
					x-r, y-r, x+r, y, x-r*0.4, y+r)
			case "poeira":
				for k := 0; k < 8; k++ {
					fmt.Fprintf(&b, "<circle cx=\"%.0f\" cy=\"%.0f\" r=\"1.8\" fill=\"#fff\" opacity=\"0.85\"/>\n",
						x+float64((k*29)%40-20), y+float64((k*17)%30-15))
				}
			}
		}
		// véu de desbotamento
		fmt.Fprintf(&b, "<rect x=\"0\" y=\"0\" width=\"320\" height=\"240\" fill=\"#e8dcc0\" opacity=\"%.2f\"/>\n",
			math.Min(0.55, f.DesbotadoPct/100*0.8))
	}
	b.WriteString("</g>\n")
	return b.String()
}

func AntesDepoisSVG(f Foto) string {
	a := analisar(f)
	return fmt.Sprintf(
		"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"656\" height=\"268\" viewBox=\"0 0 656 268\">\n"+
			"<title>antes e depois — %s</title>\n<rect width=\"656\" height=\"268\" fill=\"#241a12\"/>\n%s%s"+
			"<text x=\"160\" y=\"260\" text-anchor=\"middle\" font-family=\"sans-serif\" font-size=\"13\" fill=\"#d8c8a8\">antes (como chegou à mesa)</text>\n"+
			"<text x=\"496\" y=\"260\" text-anchor=\"middle\" font-family=\"sans-serif\" font-size=\"13\" fill=\"#ffd27a\">depois (recuperabilidade %.0f/100)</text>\n</svg>\n",
		escapar(f.Titulo), cenaSVG(0, false, f), cenaSVG(336, true, f), a.Recuperabilidade)
}

func escapar(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;")
	return r.Replace(s)
}

func fotoDemo() Foto {
	return Foto{
		Titulo: "Família no quintal da casa da vó", Ano: 1962,
		LarguraCm: 12.7, AlturaCm: 8.9, DesbotadoPct: 38, ContrastePct: 62,
		Danos: []Dano{
			{Tipo: "risco", Gravidade: 3, AreaPct: 2.5, X: 0.42, Y: 0.35},
			{Tipo: "risco", Gravidade: 2, AreaPct: 1.2, X: 0.7, Y: 0.6},
			{Tipo: "mancha", Gravidade: 4, AreaPct: 6.0, X: 0.18, Y: 0.78},
			{Tipo: "dobra", Gravidade: 3, AreaPct: 3.0, X: 0.55, Y: 0.5},
			{Tipo: "poeira", Gravidade: 1, AreaPct: 4.0, X: 0.8, Y: 0.25},
			{Tipo: "mofo", Gravidade: 2, AreaPct: 1.8, X: 0.06, Y: 0.12},
			{Tipo: "desbotado", Gravidade: 3, AreaPct: 100, X: 0.5, Y: 0.5},
		},
	}
}
