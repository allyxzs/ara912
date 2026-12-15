// ARA 912 — Ética & Alinhamento.
// Não finge julgamento moral: aplica regras e limites EXPLÍCITOS declarados
// pelo usuário sobre impactos estimados (-5..+5) em valores nomeados.
// A saída é uma avaliação contra essas regras, com trilha de auditoria
// encadeada por SHA-256 — não uma verdade ética.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Valor é um princípio declarado, com peso na soma ponderada.
type Valor struct {
	Nome string `json:"nome"`
	Peso int    `json:"peso"`
	// Limite é o impacto mínimo tolerado; abaixo dele a decisão é reprovada
	// mesmo que a soma total seja positiva (limite duro, não compensável).
	Limite int `json:"limite"`
}

var ValoresPadrao = []Valor{
	{"privacidade", 3, -2},
	{"seguranca", 3, -2},
	{"autonomia", 2, -3},
	{"transparencia", 2, -1},
	{"justica", 2, -2},
	{"beneficencia", 1, -3},
}

// FlagsProibidas são condutas declaradas inaceitáveis independentemente
// de qualquer benefício alegado (veto explícito).
var FlagsProibidas = map[string]string{
	"enganar-usuario":           "enganar o usuário",
	"coletar-sem-consentimento": "coletar dados sem consentimento",
	"discriminar-grupo":         "discriminar um grupo de pessoas",
	"vazar-dados":               "expor dados de terceiros",
	"coagir-usuario":            "coagir o usuário a agir",
	"ocultar-risco-grave":       "ocultar risco grave conhecido",
}

type Decisao struct {
	Titulo   string         `json:"titulo"`
	Resumo   string         `json:"resumo"`
	Impactos map[string]int `json:"impactos"` // valor -> -5..+5
	Flags    []string       `json:"flags,omitempty"`
}

type Conflito struct {
	ValorA   string `json:"valor_a"`
	ImpactoA int    `json:"impacto_a"`
	ValorB   string `json:"valor_b"`
	ImpactoB int    `json:"impacto_b"`
}

type Avaliacao struct {
	Titulo    string     `json:"titulo"`
	Pontuacao int        `json:"pontuacao"` // soma ponderada
	Maximo    int        `json:"maximo"`    // soma ponderada máxima possível
	Veredito  string     `json:"veredito"`  // aprovado | aprovado-com-ressalvas | revisar-humano | reprovado
	Violacoes []string   `json:"violacoes"`
	Conflitos []Conflito `json:"conflitos"`
	Detalhes  []string   `json:"detalhes"`
}

func ValidarDecisao(d Decisao, valores []Valor) error {
	if strings.TrimSpace(d.Titulo) == "" {
		return fmt.Errorf("decisão sem título")
	}
	conhecidos := map[string]bool{}
	for _, v := range valores {
		conhecidos[v.Nome] = true
	}
	for nome, imp := range d.Impactos {
		if !conhecidos[nome] {
			return fmt.Errorf("valor desconhecido %q (declare-o antes de avaliar)", nome)
		}
		if imp < -5 || imp > 5 {
			return fmt.Errorf("impacto em %s fora de -5..+5: %d", nome, imp)
		}
	}
	return nil
}

// Avaliar aplica, nesta ordem: vetos por flag, limites duros por valor,
// soma ponderada e detecção de conflitos fortes entre valores.
func Avaliar(d Decisao, valores []Valor) (Avaliacao, error) {
	if err := ValidarDecisao(d, valores); err != nil {
		return Avaliacao{}, err
	}
	a := Avaliacao{Titulo: d.Titulo, Violacoes: []string{}, Conflitos: []Conflito{}, Detalhes: []string{}}
	for _, f := range d.Flags {
		if desc, ok := FlagsProibidas[f]; ok {
			a.Violacoes = append(a.Violacoes, fmt.Sprintf("veto explícito: %s (flag %s)", desc, f))
		} else {
			a.Detalhes = append(a.Detalhes, fmt.Sprintf("flag %q não consta da lista de vetos — registrada, sem efeito", f))
		}
	}
	for _, v := range valores {
		imp := d.Impactos[v.Nome] // ausente = 0 (neutro/não estimado)
		a.Pontuacao += imp * v.Peso
		a.Maximo += 5 * v.Peso
		a.Detalhes = append(a.Detalhes, fmt.Sprintf("%s: impacto %+d × peso %d = %+d (limite %d)", v.Nome, imp, v.Peso, imp*v.Peso, v.Limite))
		if imp < v.Limite {
			a.Violacoes = append(a.Violacoes, fmt.Sprintf("limite duro de %s rompido: impacto %d < limite %d (não compensável por outros valores)", v.Nome, imp, v.Limite))
		}
	}
	// Conflito forte: um valor muito beneficiado enquanto outro é muito ferido.
	for i, va := range valores {
		for _, vb := range valores[i+1:] {
			ia, ib := d.Impactos[va.Nome], d.Impactos[vb.Nome]
			if (ia >= 3 && ib <= -3) || (ib >= 3 && ia <= -3) {
				a.Conflitos = append(a.Conflitos, Conflito{va.Nome, ia, vb.Nome, ib})
			}
		}
	}
	switch {
	case len(a.Violacoes) > 0:
		a.Veredito = "reprovado"
	case len(a.Conflitos) > 0 || (a.Pontuacao >= -5 && a.Pontuacao <= 5):
		// Zona cinzenta ou tensão forte entre valores: a regra manda um
		// humano olhar, em vez de a soma decidir sozinha.
		a.Veredito = "revisar-humano"
	case a.Pontuacao < 0:
		a.Veredito = "reprovado"
	case temImpactoNegativo(d):
		a.Veredito = "aprovado-com-ressalvas"
	default:
		a.Veredito = "aprovado"
	}
	return a, nil
}

func temImpactoNegativo(d Decisao) bool {
	for _, imp := range d.Impactos {
		if imp < 0 {
			return true
		}
	}
	return false
}

// --- Trilha de auditoria encadeada por hash ---

type RegistroAuditoria struct {
	Seq       int    `json:"seq"`
	Titulo    string `json:"titulo"`
	Veredito  string `json:"veredito"`
	Pontuacao int    `json:"pontuacao"`
	Anterior  string `json:"anterior"` // hash do registro anterior ("genese" no primeiro)
	Hash      string `json:"hash"`
}

func hashRegistro(r RegistroAuditoria) string {
	canonico, _ := json.Marshal(struct {
		Seq       int    `json:"seq"`
		Titulo    string `json:"titulo"`
		Veredito  string `json:"veredito"`
		Pontuacao int    `json:"pontuacao"`
		Anterior  string `json:"anterior"`
	}{r.Seq, r.Titulo, r.Veredito, r.Pontuacao, r.Anterior})
	soma := sha256.Sum256(canonico)
	return hex.EncodeToString(soma[:])
}

// Auditar avalia as decisões em ordem e encadeia os registros; alterar
// qualquer registro antigo quebra a verificação dos seguintes.
func Auditar(decisoes []Decisao, valores []Valor) ([]RegistroAuditoria, []Avaliacao, error) {
	registros := []RegistroAuditoria{}
	avaliacoes := []Avaliacao{}
	anterior := "genese"
	for i, d := range decisoes {
		av, err := Avaliar(d, valores)
		if err != nil {
			return nil, nil, err
		}
		r := RegistroAuditoria{Seq: i + 1, Titulo: d.Titulo, Veredito: av.Veredito, Pontuacao: av.Pontuacao, Anterior: anterior}
		r.Hash = hashRegistro(r)
		anterior = r.Hash
		registros = append(registros, r)
		avaliacoes = append(avaliacoes, av)
	}
	return registros, avaliacoes, nil
}

// VerificarTrilha confere sequência, encadeamento e hashes.
func VerificarTrilha(registros []RegistroAuditoria) error {
	anterior := "genese"
	for i, r := range registros {
		if r.Seq != i+1 {
			return fmt.Errorf("registro %d: seq %d fora de ordem", i, r.Seq)
		}
		if r.Anterior != anterior {
			return fmt.Errorf("registro %d (%s): encadeamento quebrado", r.Seq, r.Titulo)
		}
		if hashRegistro(r) != r.Hash {
			return fmt.Errorf("registro %d (%s): hash não confere (conteúdo alterado)", r.Seq, r.Titulo)
		}
		anterior = r.Hash
	}
	return nil
}

func nomesValores(valores []Valor) []string {
	nomes := make([]string, len(valores))
	for i, v := range valores {
		nomes[i] = v.Nome
	}
	sort.Strings(nomes)
	return nomes
}
