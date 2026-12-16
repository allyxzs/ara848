package main

import (
	"strings"
	"testing"
)

func TestDemoFixa(t *testing.T) {
	f := fotoDemo()
	a := analisar(f)
	if len(f.Danos) != 7 {
		t.Fatalf("demo devia ter 7 danos, tem %d", len(f.Danos))
	}
	if a.PorTipo["risco"] != 2 || a.PorTipo["mofo"] != 1 {
		t.Fatalf("por_tipo inesperado: %v", a.PorTipo)
	}
	// área afetada soma tudo menos o desbotamento global
	if a.AreaAfetadaPct != 18.5 {
		t.Fatalf("área afetada = %.1f, esperado 18.5", a.AreaAfetadaPct)
	}
	if a.Recuperabilidade <= 0 || a.Recuperabilidade > 100 {
		t.Fatalf("recuperabilidade fora da faixa: %.1f", a.Recuperabilidade)
	}
	if a.TempoTotalMin <= 0 {
		t.Fatal("tempo total devia ser positivo")
	}
}

func TestPlanoOrdemEMofoPrimeiro(t *testing.T) {
	a := analisar(fotoDemo())
	if !strings.Contains(a.Plano[0].Nome, "Isolamento") {
		t.Fatalf("com mofo, isolamento vem primeiro; veio %q", a.Plano[0].Nome)
	}
	for i, e := range a.Plano {
		if e.Ordem != i+1 {
			t.Fatalf("etapa %d com ordem %d", i, e.Ordem)
		}
		if e.Minutos <= 0 {
			t.Fatalf("etapa %q sem tempo", e.Nome)
		}
	}
	ultima := a.Plano[len(a.Plano)-1]
	if ultima.Nome != "Arquivamento" {
		t.Fatalf("última etapa devia ser Arquivamento, é %q", ultima.Nome)
	}
}

func TestSemDanosRecuperaQuaseTudo(t *testing.T) {
	f := Foto{Titulo: "Foto nova", Ano: 2020, LarguraCm: 10, AlturaCm: 15, ContrastePct: 100}
	a := analisar(f)
	if a.Recuperabilidade < 95 {
		t.Fatalf("foto íntegra devia recuperar ~99, veio %.1f", a.Recuperabilidade)
	}
}

func TestDanoGraveDerrubaNota(t *testing.T) {
	leve := analisar(Foto{Titulo: "a", LarguraCm: 10, AlturaCm: 15, ContrastePct: 90,
		Danos: []Dano{{Tipo: "poeira", Gravidade: 1, AreaPct: 2}}})
	grave := analisar(Foto{Titulo: "b", LarguraCm: 10, AlturaCm: 15, ContrastePct: 40, DesbotadoPct: 60,
		Danos: []Dano{{Tipo: "rasgo", Gravidade: 5, AreaPct: 30}, {Tipo: "mofo", Gravidade: 5, AreaPct: 20}}})
	if grave.Recuperabilidade >= leve.Recuperabilidade {
		t.Fatalf("grave %.1f devia ser menor que leve %.1f", grave.Recuperabilidade, leve.Recuperabilidade)
	}
	temAvisoRasgo := false
	for _, av := range grave.Avisos {
		if strings.Contains(av, "inferência") {
			temAvisoRasgo = true
		}
	}
	if !temAvisoRasgo {
		t.Fatal("rasgo devia gerar aviso de inferência")
	}
}

func TestValidacao(t *testing.T) {
	casos := []string{
		`{"titulo":"","largura_cm":10,"altura_cm":15}`,
		`{"titulo":"x","largura_cm":0,"altura_cm":15}`,
		`{"titulo":"x","largura_cm":10,"altura_cm":15,"danos":[{"tipo":"queimadura","gravidade":3,"area_pct":5}]}`,
		`{"titulo":"x","largura_cm":10,"altura_cm":15,"danos":[{"tipo":"risco","gravidade":9,"area_pct":5}]}`,
		`{"titulo":"x","largura_cm":10,"altura_cm":15,"danos":[{"tipo":"risco","gravidade":3,"area_pct":140}]}`,
		`{json quebrado`,
	}
	for _, c := range casos {
		if _, err := FotoDeJSON([]byte(c)); err == nil {
			t.Fatalf("devia falhar: %s", c)
		}
	}
	f, err := FotoDeJSON([]byte(`{"titulo":"x","ano":1950,"largura_cm":9,"altura_cm":13,"desbotado_pct":20,"danos":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if f.ContrastePct != 80 {
		t.Fatalf("contraste derivado = %.0f, esperado 80", f.ContrastePct)
	}
}

func TestAntesDepoisDeterministico(t *testing.T) {
	f := fotoDemo()
	s1, s2 := AntesDepoisSVG(f), AntesDepoisSVG(f)
	if s1 != s2 {
		t.Fatal("antes/depois não é determinístico")
	}
	if !strings.Contains(s1, "antes (como chegou") || !strings.Contains(s1, "depois (recuperabilidade") {
		t.Fatal("rótulos antes/depois ausentes")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("gráfico não é determinístico")
	}
	if !strings.Contains(graficoSVG(), "recuperabilidade") {
		t.Fatal("gráfico sem recuperabilidade")
	}
}

func TestRelatorioDemo(t *testing.T) {
	r := demoTexto()
	for _, trecho := range []string{"Família no quintal", "1962", "plano de restauração", "avisos:"} {
		if !strings.Contains(r, trecho) {
			t.Fatalf("relatório sem %q", trecho)
		}
	}
}
