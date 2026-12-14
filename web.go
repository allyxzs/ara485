package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Servir sobe a parede de escaninhos só em 127.0.0.1.
// A web só faz dry-run: aplicar/desfazer é exclusivo do CLI com --confirmar.
func Servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 485 ArrumaDownloads em http://%s (só nesta máquina; web = dry-run)\n", endereco)
	return http.ListenAndServe(endereco, NovoHandler())
}

func NovoHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			if r.Method != http.MethodGet {
				erroJSON(w, http.StatusMethodNotAllowed, "método não permitido")
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, PaginaHTML)
		case "/api/saude":
			if r.Method != http.MethodGet {
				erroJSON(w, http.StatusMethodNotAllowed, "método não permitido")
				return
			}
			escreverJSON(w, http.StatusOK, map[string]any{
				"ok": true, "ferramenta": "ARA 485 ArrumaDownloads", "modo": "dry-run",
			})
		case "/api/demo":
			if r.Method != http.MethodGet {
				erroJSON(w, http.StatusMethodNotAllowed, "método não permitido")
				return
			}
			escreverJSON(w, http.StatusOK, PlanoDemo())
		case "/api/scan":
			if r.Method != http.MethodPost {
				erroJSON(w, http.StatusMethodNotAllowed, "use POST")
				return
			}
			var pedido struct {
				Pasta     string `json:"pasta"`
				IdadeDias *int   `json:"idadeDias"`
				GrandeMB  *int64 `json:"grandeMB"`
			}
			dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
			if err := dec.Decode(&pedido); err != nil {
				erroJSON(w, http.StatusBadRequest, "JSON inválido")
				return
			}
			if pedido.Pasta == "" {
				erroJSON(w, http.StatusBadRequest, "informe a pasta")
				return
			}
			regras := RegrasPadrao()
			if pedido.IdadeDias != nil {
				if *pedido.IdadeDias < 0 {
					erroJSON(w, http.StatusBadRequest, "idadeDias não pode ser negativo")
					return
				}
				regras.IdadeDias = *pedido.IdadeDias
			}
			if pedido.GrandeMB != nil {
				if *pedido.GrandeMB <= 0 {
					erroJSON(w, http.StatusBadRequest, "grandeMB deve ser positivo")
					return
				}
				regras.GrandeBytes = *pedido.GrandeMB * 1_000_000
			}
			plano, err := Escanear(pedido.Pasta, regras, time.Now())
			if err != nil {
				erroJSON(w, http.StatusBadRequest, err.Error())
				return
			}
			escreverJSON(w, http.StatusOK, plano)
		default:
			erroJSON(w, http.StatusNotFound, "rota não encontrada")
		}
	})
}

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]any{"erro": msg})
}
