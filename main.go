// Servidor HTTP mínimo em Go para o Fabroku. Só usa a biblioteca padrão.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"
)

func main() {
	porta := os.Getenv("PORT") // o Fabroku define a porta
	if porta == "" {
		porta = "5000"
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html><html lang="pt-BR"><meta charset="utf-8"><title>Olá, Fabroku</title>
<body style="font-family:system-ui;background:#11111f;color:#eee;display:grid;place-items:center;min-height:100vh;margin:0">
<main style="text-align:center"><h1>Olá, Fabroku 👋</h1><p>Go %s rodando no Fabroku.</p></main></body></html>`, runtime.Version())
	})

	http.HandleFunc("/saude", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})

	log.Printf("ouvindo na porta %s", porta)
	log.Fatal(http.ListenAndServe(":"+porta, nil))
}
