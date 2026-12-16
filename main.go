// CLI do ARA 848 — Restauração de Fotos.
package main

import (
	"fmt"
	"os"
	"strconv"
)

func uso() {
	fmt.Fprintln(os.Stderr, `ARA 848 · Restauração de Fotos — fotos antigas recuperadas, local e privado

uso:
  ara848 demo
  ara848 restaurar <foto.json> [--svg saida.svg]
  ara848 grafico [saida.svg]
  ara848 serve [--porta N]
  ara848 --version`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		os.Exit(1)
	}
	switch args[0] {
	case "--version", "-V":
		fmt.Println("ara848 1.0.0")
	case "demo":
		fmt.Print(demoTexto())
	case "restaurar":
		if len(args) < 2 {
			uso()
			os.Exit(1)
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "não consegui ler %s: %v\n", args[1], err)
			os.Exit(1)
		}
		f, err := FotoDeJSON(dados)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Print(relatorio(f))
		for i, a := range args {
			if a == "--svg" && i+1 < len(args) {
				if err := os.WriteFile(args[i+1], []byte(AntesDepoisSVG(f)), 0o644); err != nil {
					fmt.Fprintf(os.Stderr, "não consegui escrever %s: %v\n", args[i+1], err)
					os.Exit(1)
				}
				fmt.Printf("\nantes/depois gravado em %s\n", args[i+1])
			}
		}
	case "grafico":
		svg := graficoSVG()
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintf(os.Stderr, "não consegui escrever %s: %v\n", args[1], err)
				os.Exit(1)
			}
		} else {
			fmt.Print(svg)
		}
	case "serve":
		porta := portaPadrao
		for i, a := range args {
			if a == "--porta" && i+1 < len(args) {
				if v, err := strconv.Atoi(args[i+1]); err == nil {
					porta = v
				}
			}
		}
		if err := servir(porta); err != nil {
			fmt.Fprintf(os.Stderr, "servidor não subiu na porta %d: %v\n", porta, err)
			os.Exit(1)
		}
	default:
		uso()
		os.Exit(1)
	}
}
