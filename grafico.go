package main

import (
	"fmt"
	"html"
	"strings"
)

// GraficoSVG desenha a grade do dia como faixas proporcionais ao
// horário, com o marcador do "agora". Determinístico byte a byte.
func GraficoSVG(r Resultado) string {
	const (
		largura   = 800
		altura    = 470
		margem    = 60
		util      = largura - 2*margem
		inicioDia = 6 * 60
		fimDia    = 21 * 60
	)
	x := func(min int) int { return margem + (min-inicioDia)*util/(fimDia-inicioDia) }
	cores := []string{"#ffb347", "#ff7a59", "#ffd166", "#e85d75", "#f4a261", "#ffb347", "#c77dff"}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="800" height="470" fill="#14060a"/>` + "\n")
	b.WriteString(`<text x="60" y="56" fill="#fff6e8" font-size="26" font-family="sans-serif" font-weight="bold">ARA 239 · Rádio Comunitária</text>` + "\n")
	fmt.Fprintf(&b, `<text x="60" y="84" fill="#d8a97e" font-size="15" font-family="sans-serif">%s · agora %s · no ar: %s</text>`+"\n",
		html.EscapeString(r.Emissora), r.Agora, html.EscapeString(r.NoAr))
	for i, p := range r.Grade {
		inicio, _ := minutos(p.Inicio)
		fim, _ := minutos(p.Fim)
		y := 116 + i*42
		cor := cores[i%len(cores)]
		opacidade := "0.45"
		if p.Estado == "no ar" {
			opacidade = "1"
		}
		fmt.Fprintf(&b, `<text x="60" y="%d" fill="#d8a97e" font-size="13" font-family="monospace">%s</text>`+"\n", y+17, p.Inicio)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="24" rx="8" fill="%s" opacity="%s"/>`+"\n",
			x(inicio), y, x(fim)-x(inicio), cor, opacidade)
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="#fff6e8" font-size="14" font-family="sans-serif">%s · %s</text>`+"\n",
			x(fim)+10, y+17, html.EscapeString(p.Nome), html.EscapeString(p.Locutor))
	}
	agoraMin, _ := minutos(r.Agora)
	fmt.Fprintf(&b, `<line x1="%d" y1="104" x2="%d" y2="424" stroke="#ff3b30" stroke-width="2"/>`+"\n", x(agoraMin), x(agoraMin))
	fmt.Fprintf(&b, `<text x="%d" y="444" fill="#ff8b80" font-size="13" font-family="sans-serif">agora %s</text>`+"\n", x(agoraMin)-24, r.Agora)
	b.WriteString(`<text x="60" y="444" fill="#a97e5e" font-size="13" font-family="sans-serif">demo fictícia local</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
