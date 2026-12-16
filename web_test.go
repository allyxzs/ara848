package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["agente"] != "ara848" || corpo["porta"] != float64(8480) || corpo["ok"] != true {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestDemoERestaurar(t *testing.T) {
	mux := novoMux()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "antes_depois_svg") {
		t.Fatalf("demo: status %d", rec.Code)
	}

	corpo := `{"titulo":"Retrato do avô","ano":1948,"largura_cm":9,"altura_cm":13,` +
		`"desbotado_pct":45,"danos":[{"tipo":"rasgo","gravidade":4,"area_pct":8,"x":0.3,"y":0.4}]}`
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/restaurar", strings.NewReader(corpo)))
	if rec.Code != 200 {
		t.Fatalf("restaurar: status %d corpo %s", rec.Code, rec.Body.String())
	}
	var resp respostaFoto
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Foto.Titulo != "Retrato do avô" || len(resp.Analise.Plano) == 0 {
		t.Fatalf("resposta inesperada: %+v", resp.Foto)
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/restaurar", strings.NewReader(`{"titulo":""}`)))
	if rec.Code != 400 {
		t.Fatalf("JSON inválido devia dar 400, deu %d", rec.Code)
	}
}

func TestPaginaE404(t *testing.T) {
	mux := novoMux()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Mesa do Restaurador") {
		t.Fatalf("página: status %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "lupa") {
		t.Fatal("página sem a lupa da mesa")
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/nada", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("404 esperado, veio %d", rec.Code)
	}
}
