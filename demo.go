package main

import "time"

// Demo determinística: pasta de downloads fictícia, relógio fixo,
// nenhum acesso ao disco. Valores-âncora conferidos em teste.
func PlanoDemo() Plano {
	agora := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	type fic struct {
		nome  string
		bytes int64
		dias  int
	}
	ficticios := []fic{
		{"relatorio-final.pdf", 2_400_000, 3},
		{"contrato-assinado.pdf", 850_000, 200},
		{"foto-praia.jpg", 4_200_000, 1},
		{"captura-tela.png", 620_000, 45},
		{"instalador-editor.exe", 180_000_000, 10},
		{"backup-fotos.zip", 2_500_000_000, 120},
		{"musica-ao-vivo.mp3", 9_800_000, 5},
		{"aula-gravada.mp4", 780_000_000, 2},
		{"planilha-orcamento.xlsx", 96_000, 15},
		{"script-limpeza.py", 12_000, 7},
		{"filme.mkv.crdownload", 300_000_000, 0},
		{".oculto.txt", 1_000, 30},
		{"notas-sem-extensao", 4_000, 20},
		{"fonte-antiga.tar.gz", 45_000_000, 400},
	}
	var entradas []Entrada
	for _, f := range ficticios {
		entradas = append(entradas, Entrada{
			Nome: f.nome, Tamanho: f.bytes,
			Modificado: agora.AddDate(0, 0, -f.dias),
		})
	}
	// Já existe um relatorio-final.pdf no escaninho: colisão renomeia, não sobrescreve.
	existentes := map[string]bool{"Documentos/relatorio-final.pdf": true}
	regras := Regras{IdadeDias: 90, GrandeBytes: 100_000_000}
	return Planejar("Downloads (demo fictícia)", entradas, existentes, regras, agora)
}
