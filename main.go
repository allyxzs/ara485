package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const ajuda = `ARA 485 ArrumaDownloads — cada download no seu escaninho, sem apagar nada.

Uso:
  ara485 demo [--json]                     triagem fictícia determinística (dry-run)
  ara485 scan <pasta> [opções]             plano dry-run da pasta (não move nada)
      --idade-dias N     acima disso vai para <Categoria>/Antigos (padrão 90; 0 desliga)
      --grande-mb N      a partir disso vai para <Categoria>/Grandes (padrão 500)
      --manifesto ARQ    grava o plano reversível em JSON
      --json             imprime o plano em JSON
  ara485 aplicar <manifesto.json> --confirmar    move de verdade (nunca sobrescreve)
  ara485 desfazer <manifesto.json> --confirmar   volta tudo ao lugar original
  ara485 grafico [saida.svg]               gráfico dos escaninhos da demo
  ara485 serve [--porta 4850]              parede de escaninhos em 127.0.0.1
  ara485 help                              esta ajuda

Segurança: scan é sempre dry-run; aplicar/desfazer exigem --confirmar;
nada é apagado nem sobrescrito (colisão vira "nome (2).ext").
`

func main() {
	if err := rodar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func rodar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Print(ajuda)
		return nil
	case "demo":
		plano := PlanoDemo()
		if temFlag(args[1:], "--json") {
			return imprimirJSON(plano)
		}
		imprimirPlano(plano, true)
		return nil
	case "scan":
		return comandoScan(args[1:])
	case "aplicar", "desfazer":
		return comandoExecutar(args[0] == "desfazer", args[1:])
	case "grafico":
		saida := "assets/grafico.svg"
		if len(args) > 1 {
			saida = args[1]
		}
		if err := os.WriteFile(saida, []byte(GraficoSVG(PlanoDemo())), 0o644); err != nil {
			return err
		}
		fmt.Println("gráfico gravado em", saida)
		return nil
	case "serve":
		porta := 4850
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil || p < 1 || p > 65535 {
					return fmt.Errorf("porta inválida: %s", args[i+1])
				}
				porta = p
				i++
			} else {
				return fmt.Errorf("opção desconhecida: %s", args[i])
			}
		}
		return Servir(porta)
	default:
		fmt.Print(ajuda)
		return fmt.Errorf("comando desconhecido: %s", args[0])
	}
}

func temFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

func comandoScan(args []string) error {
	regras := RegrasPadrao()
	var pasta, manifesto string
	jsonOut := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--json":
			jsonOut = true
		case "--idade-dias", "--grande-mb", "--manifesto":
			if i+1 >= len(args) {
				return fmt.Errorf("%s exige um valor", args[i])
			}
			valor := args[i+1]
			i++
			switch args[i-1] {
			case "--manifesto":
				manifesto = valor
			case "--idade-dias":
				n, err := strconv.Atoi(valor)
				if err != nil || n < 0 {
					return fmt.Errorf("--idade-dias inválido: %s", valor)
				}
				regras.IdadeDias = n
			case "--grande-mb":
				n, err := strconv.ParseInt(valor, 10, 64)
				if err != nil || n <= 0 {
					return fmt.Errorf("--grande-mb inválido: %s", valor)
				}
				regras.GrandeBytes = n * 1_000_000
			}
		default:
			if strings.HasPrefix(args[i], "--") {
				return fmt.Errorf("opção desconhecida: %s", args[i])
			}
			if pasta != "" {
				return fmt.Errorf("informe uma pasta só")
			}
			pasta = args[i]
		}
	}
	if pasta == "" {
		return fmt.Errorf("uso: ara485 scan <pasta> [--manifesto plano.json]")
	}
	plano, err := Escanear(pasta, regras, time.Now())
	if err != nil {
		return err
	}
	if manifesto != "" {
		if err := SalvarManifesto(plano, manifesto); err != nil {
			return err
		}
	}
	if jsonOut {
		return imprimirJSON(plano)
	}
	imprimirPlano(plano, false)
	if manifesto != "" {
		fmt.Printf("\nmanifesto reversível gravado em %s\npara aplicar: ara485 aplicar %s --confirmar\n", manifesto, manifesto)
	} else {
		fmt.Println("\ndry-run: nada foi movido. Grave o plano com --manifesto plano.json para poder aplicar/desfazer.")
	}
	return nil
}

func comandoExecutar(desfazer bool, args []string) error {
	var manifesto string
	confirmar := false
	for _, a := range args {
		if a == "--confirmar" {
			confirmar = true
		} else if strings.HasPrefix(a, "--") {
			return fmt.Errorf("opção desconhecida: %s", a)
		} else if manifesto == "" {
			manifesto = a
		} else {
			return fmt.Errorf("informe um manifesto só")
		}
	}
	verbo := "aplicar"
	if desfazer {
		verbo = "desfazer"
	}
	if manifesto == "" {
		return fmt.Errorf("uso: ara485 %s <manifesto.json> --confirmar", verbo)
	}
	plano, err := LerManifesto(manifesto)
	if err != nil {
		return err
	}
	resultados, err := Executar(plano, desfazer, confirmar)
	for _, r := range resultados {
		linha := fmt.Sprintf("[%s] %s -> %s", r.Estado, r.De, r.Para)
		if r.Detalhe != "" {
			linha += " (" + r.Detalhe + ")"
		}
		fmt.Println(linha)
	}
	if err == nil {
		if desfazer {
			fmt.Println("desfeito: tudo de volta ao lugar original.")
		} else {
			fmt.Printf("aplicado. Para voltar atrás: ara485 desfazer %s --confirmar\n", manifesto)
		}
	}
	return err
}

func imprimirJSON(v any) error {
	dados, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(dados))
	return nil
}

func imprimirPlano(plano Plano, demo bool) {
	if demo {
		fmt.Println("ARA 485 ArrumaDownloads — demo fictícia (dry-run, relógio fixo 2026-12-14)")
	} else {
		fmt.Println("ARA 485 ArrumaDownloads — plano dry-run (nada foi movido)")
	}
	fmt.Printf("pasta: %s · regras: antigo > %d dias, grande ≥ %s\n",
		plano.Raiz, plano.Regras.IdadeDias, FmtTamanho(plano.Regras.GrandeBytes))
	r := plano.Resumo
	fmt.Printf("%d soltos · %d a mover (%s) · %d manter · %d ignorar · %d colisão renomeada\n\n",
		r.Total, r.Mover, FmtTamanho(r.BytesMover), r.Manter, r.Ignorar, r.Colisoes)
	for _, item := range plano.Itens {
		switch item.Acao {
		case "mover":
			fmt.Printf("[mover]   %s -> %s (%s)\n          %s\n", item.De, item.Para, FmtTamanho(item.Tamanho), item.Motivo)
		case "manter":
			fmt.Printf("[manter]  %s (%s)\n          %s\n", item.De, FmtTamanho(item.Tamanho), item.Motivo)
		default:
			fmt.Printf("[ignorar] %s\n          %s\n", item.De, item.Motivo)
		}
	}
	fmt.Print("\nescaninhos:")
	for _, c := range CategoriasOrdenadas() {
		if n := r.PorCategoria[c]; n > 0 {
			fmt.Printf(" %s %d ·", c, n)
		}
	}
	fmt.Println("\ncarimbo: TRIADO · DRY-RUN — aplicar só com manifesto + --confirmar; desfazer volta tudo.")
}
