// Servidor local do ARA 848 — só em 127.0.0.1:8480, sem log de acesso,
// sem rede externa.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const portaPadrao = 8480

type respostaFoto struct {
	Foto           Foto    `json:"foto"`
	Analise        Analise `json:"analise"`
	AntesDepoisSVG string  `json:"antes_depois_svg"`
}

func responderJSON(w http.ResponseWriter, status int, dados any) {
	corpo, _ := json.Marshal(dados)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_, _ = w.Write(corpo)
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			responderJSON(w, 404, map[string]any{"ok": false, "erro": "rota não encontrada nesta mesa de restauração"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		_, _ = io.WriteString(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, 200, map[string]any{
			"ok": true, "agente": "ara848", "nome": "Restauração de Fotos",
			"porta": portaPadrao, "versao": "1.0.0",
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		f := fotoDemo()
		responderJSON(w, 200, respostaFoto{f, analisar(f), AntesDepoisSVG(f)})
	})
	mux.HandleFunc("/api/restaurar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			responderJSON(w, 405, map[string]any{"ok": false, "erro": "use POST com o JSON da foto"})
			return
		}
		corpo, err := io.ReadAll(io.LimitReader(r.Body, 512*1024))
		if err != nil {
			responderJSON(w, 400, map[string]any{"ok": false, "erro": err.Error()})
			return
		}
		f, err := FotoDeJSON(corpo)
		if err != nil {
			responderJSON(w, 400, map[string]any{"ok": false, "erro": err.Error()})
			return
		}
		responderJSON(w, 200, respostaFoto{f, analisar(f), AntesDepoisSVG(f)})
	})
	return mux
}

func servir(porta int) error {
	fmt.Printf("ARA 848 — mesa do restaurador em http://127.0.0.1:%d (só nesta máquina; Ctrl+C apaga a luminária)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), novoMux())
}
