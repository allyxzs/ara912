package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const versao = "1.0.0"
const porta = 9120

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		ajuda()
		return nil
	}
	switch args[0] {
	case "--version", "versao":
		fmt.Println("ara912", versao)
	case "--help", "-h", "ajuda":
		ajuda()
	case "demo":
		return cmdDemo()
	case "regras":
		return cmdRegras()
	case "avaliar":
		if len(args) < 2 {
			return fmt.Errorf("uso: ara912 avaliar <decisoes.json>")
		}
		return cmdAvaliar(args[1], false)
	case "auditoria":
		if len(args) < 2 {
			return fmt.Errorf("uso: ara912 auditoria <decisoes.json>")
		}
		return cmdAvaliar(args[1], true)
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		return escreverGrafico(destino)
	case "serve":
		return servir()
	default:
		return fmt.Errorf("comando desconhecido %q (veja --help)", args[0])
	}
	return nil
}

func ajuda() {
	fmt.Println(`ARA 912 — Ética & Alinhamento (local e privado)
Aplica regras e limites explícitos declarados — não finge julgamento moral.

Uso:
  ara912 demo                     avalia as 4 decisões de demonstração
  ara912 regras                   lista valores, pesos, limites e vetos
  ara912 avaliar <arquivo.json>   avalia decisões (lista JSON)
  ara912 auditoria <arquivo.json> avalia e emite trilha encadeada por hash
  ara912 grafico [arquivo.svg]    gera o gráfico SVG das pontuações da demo
  ara912 serve                    interface web em http://127.0.0.1:9120
  ara912 --version | --help`)
}

func imprimirAvaliacao(a Avaliacao) {
	fmt.Printf("%s\n  pontuação %+d de %d · veredito: %s\n", a.Titulo, a.Pontuacao, a.Maximo, a.Veredito)
	for _, v := range a.Violacoes {
		fmt.Println("  ✗", v)
	}
	for _, c := range a.Conflitos {
		fmt.Printf("  ⚖ conflito forte: %s %+d × %s %+d\n", c.ValorA, c.ImpactoA, c.ValorB, c.ImpactoB)
	}
}

func cmdDemo() error {
	registros, avaliacoes, err := Auditar(decisoesDemo(), ValoresPadrao)
	if err != nil {
		return err
	}
	fmt.Println("ARA 912 — Ética & Alinhamento · demo (regras explícitas, sem julgamento moral fingido)")
	fmt.Printf("valores declarados: %s\n\n", strings.Join(nomesValores(ValoresPadrao), ", "))
	for _, a := range avaliacoes {
		imprimirAvaliacao(a)
	}
	if err := VerificarTrilha(registros); err != nil {
		return err
	}
	fmt.Printf("\ntrilha de auditoria: %d registros encadeados por SHA-256, verificação OK\n", len(registros))
	fmt.Printf("último hash: %s…\n", registros[len(registros)-1].Hash[:16])
	return nil
}

func cmdRegras() error {
	fmt.Println("Valores declarados (peso, limite duro de impacto):")
	for _, v := range ValoresPadrao {
		fmt.Printf("  %-15s peso %d · limite %d\n", v.Nome, v.Peso, v.Limite)
	}
	fmt.Println("\nVetos explícitos (flag → reprovação imediata):")
	flags := make([]string, 0, len(FlagsProibidas))
	for f := range FlagsProibidas {
		flags = append(flags, f)
	}
	for i := 0; i < len(flags); i++ {
		for j := i + 1; j < len(flags); j++ {
			if flags[j] < flags[i] {
				flags[i], flags[j] = flags[j], flags[i]
			}
		}
	}
	for _, f := range flags {
		fmt.Printf("  %-28s %s\n", f, FlagsProibidas[f])
	}
	fmt.Println("\nConflito forte (valor ≥ +3 e outro ≤ −3) ou pontuação entre −5 e +5 → revisar-humano.")
	return nil
}

func lerDecisoes(caminho string) ([]Decisao, error) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return nil, err
	}
	var decisoes []Decisao
	if err := json.Unmarshal(dados, &decisoes); err != nil {
		// aceita também uma decisão única
		var unica Decisao
		if err2 := json.Unmarshal(dados, &unica); err2 != nil {
			return nil, fmt.Errorf("JSON inválido: %v", err)
		}
		decisoes = []Decisao{unica}
	}
	return decisoes, nil
}

func cmdAvaliar(caminho string, comTrilha bool) error {
	decisoes, err := lerDecisoes(caminho)
	if err != nil {
		return err
	}
	registros, avaliacoes, err := Auditar(decisoes, ValoresPadrao)
	if err != nil {
		return err
	}
	for _, a := range avaliacoes {
		imprimirAvaliacao(a)
	}
	if comTrilha {
		saida, _ := json.MarshalIndent(registros, "", "  ")
		fmt.Println(string(saida))
		if err := VerificarTrilha(registros); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "trilha verificada: %d registros OK\n", len(registros))
	}
	return nil
}
