package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"sandbox/simsrv"
)

type apiResponse struct {
	OK    bool        `json:"ok"`
	Data  interface{} `json:"data,omitempty"`
	Error string      `json:"error,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func handleSimulate(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}

	var req simsrv.BatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON: " + err.Error()})
		return
	}

	if req.Iterations <= 0 {
		req.Iterations = 100000
	}
	if req.Iterations > 10000000 {
		req.Iterations = 10000000
	}

	result := simsrv.Run(req)
	writeJSON(w, http.StatusOK, apiResponse{OK: true, Data: result})
}

func handleBalance(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}

	var req simsrv.BalanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON: " + err.Error()})
		return
	}

	if req.Iterations <= 0 {
		req.Iterations = 50000
	}
	if req.Iterations > 200000 {
		req.Iterations = 200000
	}
	if req.MaxTrials <= 0 {
		req.MaxTrials = 15
	}
	if req.MaxTrials > 50 {
		req.MaxTrials = 50
	}

	result := simsrv.Balance(req)
	writeJSON(w, http.StatusOK, apiResponse{OK: true, Data: result})
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/simulate", handleSimulate)
	mux.HandleFunc("/api/balance", handleBalance)

	fs := http.FileServer(http.Dir("web"))
	mux.Handle("/", http.StripPrefix("/", fs))

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	log.Println("Battle Sandbox server listening on :8080")
	log.Println("Open http://localhost:8080 in your browser")
	log.Fatal(srv.ListenAndServe())
}
