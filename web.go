package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, map[string]any{"ok": true, "agente": "ara912", "versao": versao, "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		registros, avaliacoes, err := Auditar(decisoesDemo(), ValoresPadrao)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		responderJSON(w, map[string]any{
			"valores": ValoresPadrao, "decisoes": decisoesDemo(),
			"avaliacoes": avaliacoes, "auditoria": registros,
			"aviso": "Regras explícitas declaradas — não é julgamento moral nem garantia ética.",
		})
	})
	mux.HandleFunc("/api/avaliar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", 405)
			return
		}
		var d Decisao
		if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
			http.Error(w, "JSON inválido", 400)
			return
		}
		a, err := Avaliar(d, ValoresPadrao)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		responderJSON(w, a)
	})
	return mux
}

func responderJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func servir() error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 912 — balança do tribunal em http://%s (só localhost)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
