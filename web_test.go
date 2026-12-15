package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	r, err := http.Get(srv.URL + "/api/health")
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("health: %v %v", r, err)
	}
	r, err = http.Get(srv.URL + "/api/demo")
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("demo: %v %v", r, err)
	}
	var corpo struct {
		Avaliacoes []Avaliacao         `json:"avaliacoes"`
		Auditoria  []RegistroAuditoria `json:"auditoria"`
	}
	if err := json.NewDecoder(r.Body).Decode(&corpo); err != nil {
		t.Fatal(err)
	}
	if len(corpo.Avaliacoes) != 4 || corpo.Avaliacoes[0].Pontuacao != 34 {
		t.Fatalf("demo inesperada: %+v", corpo.Avaliacoes)
	}
	if err := VerificarTrilha(corpo.Auditoria); err != nil {
		t.Fatal(err)
	}
}

func TestAvaliarViaAPI(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	r, err := http.Post(srv.URL+"/api/avaliar", "application/json",
		strings.NewReader(`{"titulo":"Teste","impactos":{"privacidade":-5},"flags":["vazar-dados"]}`))
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("avaliar: %v %v", r, err)
	}
	var a Avaliacao
	if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
		t.Fatal(err)
	}
	if a.Veredito != "reprovado" || len(a.Violacoes) != 2 {
		t.Fatalf("esperava veto + limite duro: %+v", a)
	}
}
