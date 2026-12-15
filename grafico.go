package main

import (
	"fmt"
	"os"
	"strings"
)

// graficoSVG desenha as pontuações ponderadas da demo (determinístico).
func graficoSVG() string {
	_, avaliacoes, _ := Auditar(decisoesDemo(), ValoresPadrao)
	const largura, altura = 820, 360
	const centroX = 410
	escala := 340.0 / 65.0 // pontuação máxima possível = 65
	cores := map[string]string{
		"aprovado": "#2e7d4f", "aprovado-com-ressalvas": "#7ba23f",
		"revisar-humano": "#c98a1b", "reprovado": "#b03a2e",
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="820" height="360" fill="#f7f1e3"/>` + "\n")
	b.WriteString(`<text x="410" y="36" text-anchor="middle" font-family="Georgia,serif" font-size="21" fill="#3a2c18">ARA 912 — pontuação ponderada das decisões da demo</text>` + "\n")
	b.WriteString(`<text x="410" y="58" text-anchor="middle" font-family="Georgia,serif" font-size="13" fill="#6b5836">regras explícitas declaradas; limites duros e vetos não são compensáveis</text>` + "\n")
	fmt.Fprintf(&b, `<line x1="%d" y1="76" x2="%d" y2="316" stroke="#3a2c18" stroke-width="2"/>`+"\n", centroX, centroX)
	for i, a := range avaliacoes {
		y := 92 + i*58
		w := int(float64(a.Pontuacao) * escala)
		x := centroX
		if w < 0 {
			x = centroX + w
			w = -w
		}
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="26" fill="%s"/>`+"\n", x, y, w, cores[a.Veredito])
		rotulo := a.Titulo
		if len([]rune(rotulo)) > 44 {
			rotulo = string([]rune(rotulo)[:43]) + "…"
		}
		fmt.Fprintf(&b, `<text x="410" y="%d" text-anchor="middle" font-family="Georgia,serif" font-size="13" fill="#3a2c18">%s</text>`+"\n", y-6, escaparXML(rotulo))
		ancora, tx := "start", centroX+int(float64(a.Pontuacao)*escala)+8
		if a.Pontuacao < 0 {
			ancora, tx = "end", centroX+int(float64(a.Pontuacao)*escala)-8
		}
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="%s" font-family="Georgia,serif" font-size="14" fill="#3a2c18">%+d · %s</text>`+"\n", tx, y+18, ancora, a.Pontuacao, a.Veredito)
	}
	b.WriteString(`<text x="410" y="344" text-anchor="middle" font-family="Georgia,serif" font-size="12" fill="#6b5836">máximo possível: 65 · zona −5..+5 ou conflito forte → revisar-humano</text>` + "\n</svg>\n")
	return b.String()
}

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}

func escreverGrafico(destino string) error {
	if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
		return err
	}
	fmt.Println("gráfico escrito em", destino)
	return nil
}
