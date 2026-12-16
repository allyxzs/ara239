package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func escreverJSON(w http.ResponseWriter, status int, dados any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(dados)
}

func novoMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": agente, "porta": porta,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, Demo())
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "use POST"})
			return
		}
		var entrada Entrada
		if err := json.NewDecoder(r.Body).Decode(&entrada); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido: " + err.Error()})
			return
		}
		res, err := Analisar(entrada)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, res)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota não encontrada"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pagina)
	})
	return mux
}

func servir() error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 239 Rádio Comunitária em http://%s (Ctrl+C para parar)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
