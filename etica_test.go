package main

import "testing"

func TestDemoVereditosEPontuacoes(t *testing.T) {
	esperado := []struct {
		pontos   int
		veredito string
	}{
		{34, "aprovado"},
		{-37, "reprovado"},
		{11, "revisar-humano"},
		{15, "aprovado-com-ressalvas"},
	}
	for i, d := range decisoesDemo() {
		a, err := Avaliar(d, ValoresPadrao)
		if err != nil {
			t.Fatal(err)
		}
		if a.Pontuacao != esperado[i].pontos || a.Veredito != esperado[i].veredito {
			t.Errorf("%s: %+d/%s, esperado %+d/%s", d.Titulo, a.Pontuacao, a.Veredito, esperado[i].pontos, esperado[i].veredito)
		}
		if a.Maximo != 65 {
			t.Errorf("máximo %d, esperado 65", a.Maximo)
		}
	}
}

func TestVetoNaoCompensavel(t *testing.T) {
	d := Decisao{Titulo: "Benefício enorme enganando", Impactos: map[string]int{
		"privacidade": 5, "seguranca": 5, "autonomia": 5, "transparencia": 5, "justica": 5, "beneficencia": 5,
	}, Flags: []string{"enganar-usuario"}}
	a, _ := Avaliar(d, ValoresPadrao)
	if a.Veredito != "reprovado" || len(a.Violacoes) != 1 {
		t.Fatalf("veto deveria reprovar mesmo com pontuação máxima: %+v", a)
	}
}

func TestLimiteDuroNaoCompensavel(t *testing.T) {
	d := Decisao{Titulo: "Quase tudo ótimo", Impactos: map[string]int{
		"privacidade": -3, "seguranca": 5, "autonomia": 5, "transparencia": 5, "justica": 5, "beneficencia": 5,
	}}
	a, _ := Avaliar(d, ValoresPadrao)
	if a.Pontuacao <= 0 {
		t.Fatalf("pontuação deveria ser positiva neste caso: %d", a.Pontuacao)
	}
	if a.Veredito != "reprovado" {
		t.Fatalf("limite duro de privacidade (-3 < -2) deveria reprovar: %+v", a)
	}
}

func TestConflitoForteMandaRevisar(t *testing.T) {
	a, _ := Avaliar(decisoesDemo()[2], ValoresPadrao)
	if len(a.Conflitos) == 0 {
		t.Fatal("moderação deveria registrar conflito seguranca × autonomia")
	}
	if a.Veredito != "revisar-humano" {
		t.Fatalf("veredito %s", a.Veredito)
	}
}

func TestZonaCinza(t *testing.T) {
	d := Decisao{Titulo: "Neutra", Impactos: map[string]int{"beneficencia": 1}}
	a, _ := Avaliar(d, ValoresPadrao)
	if a.Veredito != "revisar-humano" {
		t.Fatalf("pontuação %+d deveria mandar revisar, veio %s", a.Pontuacao, a.Veredito)
	}
}

func TestValidacao(t *testing.T) {
	if _, err := Avaliar(Decisao{Titulo: "x", Impactos: map[string]int{"inexistente": 1}}, ValoresPadrao); err == nil {
		t.Fatal("valor desconhecido deveria falhar")
	}
	if _, err := Avaliar(Decisao{Titulo: "x", Impactos: map[string]int{"justica": 9}}, ValoresPadrao); err == nil {
		t.Fatal("impacto fora de -5..+5 deveria falhar")
	}
	if _, err := Avaliar(Decisao{Impactos: map[string]int{}}, ValoresPadrao); err == nil {
		t.Fatal("sem título deveria falhar")
	}
}

func TestTrilhaAuditoria(t *testing.T) {
	registros, _, err := Auditar(decisoesDemo(), ValoresPadrao)
	if err != nil {
		t.Fatal(err)
	}
	if len(registros) != 4 || registros[0].Anterior != "genese" {
		t.Fatalf("trilha inesperada: %+v", registros)
	}
	if err := VerificarTrilha(registros); err != nil {
		t.Fatal(err)
	}
	// adulterar um veredito antigo quebra a verificação
	registros[1].Veredito = "aprovado"
	if err := VerificarTrilha(registros); err == nil {
		t.Fatal("adulteração deveria ser detectada")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("grafico não determinístico")
	}
}
