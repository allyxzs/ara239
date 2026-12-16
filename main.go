package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const ajuda = `ARA 239 · Rádio Comunitária — programação, locução e participação local, privada.

Uso:
  ara239 demo                     grade fictícia analisada (offline)
  ara239 analisar <arquivo.json>  analisa grade, conflitos e recados
  ara239 grafico [saida.svg]      gráfico SVG determinístico da demo
  ara239 serve                    página em http://127.0.0.1:2390
  ara239 --version
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Print(ajuda)
		return
	}
	switch args[0] {
	case "-h", "--help", "ajuda":
		fmt.Print(ajuda)
	case "--version":
		fmt.Printf("ara239 %s\n", versao)
	case "demo":
		fmt.Print(Resumo(Demo()))
	case "analisar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara239 analisar <arquivo.json>")
			os.Exit(2)
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao ler:", err)
			os.Exit(1)
		}
		var entrada Entrada
		if err := json.Unmarshal(dados, &entrada); err != nil {
			fmt.Fprintln(os.Stderr, "JSON inválido:", err)
			os.Exit(1)
		}
		res, err := Analisar(entrada)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Print(Resumo(res))
	case "grafico":
		svg := GraficoSVG(Demo())
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "erro ao escrever:", err)
				os.Exit(1)
			}
			fmt.Printf("gráfico escrito em %s\n", args[1])
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := servir(); err != nil {
			fmt.Fprintln(os.Stderr, "erro no servidor:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n%s", args[0], ajuda)
		os.Exit(2)
	}
}
