// grafico.svg determinístico: área afetada por tipo de dano na foto da
// demo e a nota de recuperabilidade.
package main

import (
	"fmt"
	"sort"
	"strings"
)

func graficoSVG() string {
	f := fotoDemo()
	a := analisar(f)
	areaTipo := map[string]float64{}
	for _, d := range f.Danos {
		if d.Tipo != "desbotado" {
			areaTipo[d.Tipo] += d.AreaPct
		}
	}
	tipos := make([]string, 0, len(areaTipo))
	for t := range areaTipo {
		tipos = append(tipos, t)
	}
	sort.Slice(tipos, func(i, j int) bool {
		if areaTipo[tipos[i]] != areaTipo[tipos[j]] {
			return areaTipo[tipos[i]] > areaTipo[tipos[j]]
		}
		return tipos[i] < tipos[j]
	})
	cores := map[string]string{
		"mancha": "#a8763e", "poeira": "#c9b896", "dobra": "#e8dcc0",
		"risco": "#f4ecd8", "mofo": "#7a9a62", "rasgo": "#d97a52",
	}
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"720\" height=\"410\" viewBox=\"0 0 720 410\">\n")
	b.WriteString("<title>ARA 848 — área afetada por tipo de dano</title>\n")
	b.WriteString("<rect width=\"720\" height=\"410\" fill=\"#241a12\"/>\n")
	b.WriteString("<text x=\"48\" y=\"40\" font-family=\"sans-serif\" font-size=\"19\" fill=\"#f2e3c2\">Área afetada por tipo de dano — foto da demo (1962)</text>\n")
	maximo := 1.0
	for _, t := range tipos {
		if areaTipo[t] > maximo {
			maximo = areaTipo[t]
		}
	}
	for i, t := range tipos {
		y := 76 + i*46
		largura := areaTipo[t] / maximo * 420
		fmt.Fprintf(&b, "<text x=\"48\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#d8c8a8\">%s ×%d</text>\n", y+18, t, a.PorTipo[t])
		fmt.Fprintf(&b, "<rect x=\"190\" y=\"%d\" width=\"%.1f\" height=\"26\" rx=\"4\" fill=\"%s\"/>\n", y, largura, cores[t])
		fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#f2e3c2\">%.1f%%</text>\n", 198+largura, y+18, areaTipo[t])
	}
	y := 76 + len(tipos)*46 + 18
	fmt.Fprintf(&b, "<text x=\"48\" y=\"%d\" font-family=\"sans-serif\" font-size=\"16\" fill=\"#ffd27a\">recuperabilidade %.1f/100 · tempo estimado %.0f min · %d etapas</text>\n",
		y, a.Recuperabilidade, a.TempoTotalMin, len(a.Plano))
	b.WriteString("<text x=\"48\" y=\"392\" font-family=\"sans-serif\" font-size=\"12\" fill=\"#a89878\">ARA 848 · Restauração de Fotos · determinístico, gerado pelo comando grafico</text>\n</svg>\n")
	return b.String()
}
