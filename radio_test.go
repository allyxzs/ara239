package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDemoNoArEProximo(t *testing.T) {
	r := Demo()
	if r.NoAr != "Manhã de Música" {
		t.Fatalf("no ar = %q", r.NoAr)
	}
	if !strings.Contains(r.Proximo, "Almoço com Viola") {
		t.Fatalf("próximo = %q", r.Proximo)
	}
	if len(r.Conflitos) != 0 {
		t.Fatalf("conflitos inesperados: %v", r.Conflitos)
	}
	if len(r.Buracos) != 2 {
		t.Fatalf("buracos = %v", r.Buracos)
	}
}

func TestConflitoDetectado(t *testing.T) {
	r, err := Analisar(Entrada{Agora: "10:00", Programas: []Programa{
		{"A", "Um", "09:00", "11:00", false},
		{"B", "Dois", "10:30", "12:00", false},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Conflitos) != 1 {
		t.Fatalf("conflitos = %v", r.Conflitos)
	}
}

func TestBuracoDetectado(t *testing.T) {
	r, _ := Analisar(Entrada{Agora: "08:00", Programas: []Programa{
		{"A", "Um", "06:00", "07:00", false},
		{"B", "Dois", "09:00", "10:00", false},
	}})
	if len(r.Buracos) != 1 || !strings.Contains(r.Buracos[0], "120 min") {
		t.Fatalf("buracos = %v", r.Buracos)
	}
	if r.NoAr != "nenhum programa no ar neste horário" {
		t.Fatalf("no ar = %q", r.NoAr)
	}
}

func TestHorarioInvalido(t *testing.T) {
	if _, err := Analisar(Entrada{Agora: "25:00"}); err == nil {
		t.Fatal("esperava erro de horário")
	}
	if _, err := Analisar(Entrada{Agora: "10:00", Programas: []Programa{
		{"A", "Um", "11:00", "10:00", false},
	}}); err == nil {
		t.Fatal("esperava erro de fim antes do início")
	}
}

func TestMinutosPorLocutor(t *testing.T) {
	r := Demo()
	// Dona Cida: 120 + 120 = 240; Rafael Prado: 60 + 60 = 120.
	if r.MinutosLocutor[0].Locutor != "Dona Cida" || r.MinutosLocutor[0].Minutos != 240 {
		t.Fatalf("locutores = %+v", r.MinutosLocutor)
	}
	if r.HorasNoAr != 11.5 {
		t.Fatalf("horas = %v", r.HorasNoAr)
	}
}

func TestRecadosModerados(t *testing.T) {
	r := Demo()
	if !r.Recados[0].Liberado {
		t.Fatalf("recado 0 deveria liberar: %+v", r.Recados[0])
	}
	if r.Recados[1].Liberado || strings.Contains(r.Recados[1].Texto, "98765") {
		t.Fatalf("telefone não mascarado/segurado: %+v", r.Recados[1])
	}
	if r.Recados[2].Liberado {
		t.Fatalf("link deveria segurar: %+v", r.Recados[2])
	}
}

func TestMascarar(t *testing.T) {
	s := Mascarar("ana@exemplo.org (11) 98765-4321 token=abc123")
	for _, proibido := range []string{"ana@exemplo.org", "98765", "abc123"} {
		if strings.Contains(s, proibido) {
			t.Fatalf("%q vazou em %q", proibido, s)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if GraficoSVG(Demo()) != GraficoSVG(Demo()) {
		t.Fatal("gráfico não determinístico")
	}
	if !strings.Contains(GraficoSVG(Demo()), "Manhã de Música") {
		t.Fatal("gráfico sem programa atual")
	}
}

func TestServidor(t *testing.T) {
	servidor := httptest.NewServer(novoMux())
	defer servidor.Close()

	resp, err := http.Get(servidor.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if health["agente"] != "ara239" || health["porta"] != float64(2390) {
		t.Fatalf("health = %v", health)
	}

	resp, err = http.Get(servidor.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var demo Resultado
	if err := json.NewDecoder(resp.Body).Decode(&demo); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if demo.NoAr != "Manhã de Música" {
		t.Fatalf("demo no ar = %q", demo.NoAr)
	}

	resp, err = http.Get(servidor.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	corpo := make([]byte, 65536)
	n, _ := resp.Body.Read(corpo)
	resp.Body.Close()
	if !strings.Contains(string(corpo[:n]), "NO AR") {
		t.Fatal("página sem placa NO AR")
	}

	entrada := `{"emissora":"Rádio Teste","agora":"09:30","programas":[{"nome":"Café com Notícias","locutor":"Lia","inicio":"09:00","fim":"10:00","participacao":true}],"recados":[]}`
	resp, err = http.Post(servidor.URL+"/api/analisar", "application/json", strings.NewReader(entrada))
	if err != nil {
		t.Fatal(err)
	}
	var res Resultado
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if res.NoAr != "Café com Notícias" {
		t.Fatalf("POST no ar = %q", res.NoAr)
	}
}
