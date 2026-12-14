package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha os escaninhos da demo (contagem por categoria).
// Determinístico: mesmos bytes a cada geração (conferido em CI).
func GraficoSVG(plano Plano) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#5a3d24"/>` + "\n")
	for y := 0; y < 460; y += 46 { // tábuas da parede
		fmt.Fprintf(&b, `<rect y="%d" width="820" height="3" fill="#4a3018"/>`+"\n", y)
	}
	b.WriteString(`<rect x="230" y="18" width="360" height="44" rx="6" fill="#c9a227"/>` + "\n")
	b.WriteString(`<text x="410" y="47" text-anchor="middle" font-family="Georgia,serif" font-size="21" font-weight="bold" fill="#3a2a10">ARA 485 · ArrumaDownloads</text>` + "\n")
	b.WriteString(`<text x="410" y="86" text-anchor="middle" font-family="Georgia,serif" font-size="14" fill="#f3e2c2">escaninhos da demo — arquivos a mover por categoria (dry-run)</text>` + "\n")

	cats := CategoriasOrdenadas()
	for i, c := range cats {
		col, lin := i%4, i/4
		x, y := 40+col*192, 110+lin*132
		n := plano.Resumo.PorCategoria[c]
		// escaninho de madeira com fundo escuro
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="176" height="112" fill="#2e1d0e"/>`+"\n", x, y)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="176" height="112" fill="none" stroke="#8a6136" stroke-width="7"/>`+"\n", x, y)
		// envelopes empilhados conforme a contagem
		for k := 0; k < n; k++ {
			ex, ey := x+18+k*14, y+44-k*7
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="92" height="48" fill="#f6ead2" stroke="#c9b489"/>`+"\n", ex, ey)
			fmt.Fprintf(&b, `<path d="M%d %d L%d %d L%d %d" fill="none" stroke="#c9b489"/>`+"\n",
				ex, ey, ex+46, ey+26, ex+92, ey)
		}
		// etiqueta manuscrita
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="118" height="26" fill="#fbf3dd" transform="rotate(-2 %d %d)"/>`+"\n",
			x+29, y+8, x+88, y+21)
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" font-family="'Segoe Script','Bradley Hand',cursive" font-size="16" fill="#4a3018">%s · %d</text>`+"\n",
			x+88, y+27, c, n)
	}
	r := plano.Resumo
	fmt.Fprintf(&b, `<text x="40" y="408" font-family="Georgia,serif" font-size="15" fill="#f3e2c2">%d soltos · %d a mover (%s) · %d manter · %d ignorar · %d colisão renomeada</text>`+"\n",
		r.Total, r.Mover, FmtTamanho(r.BytesMover), r.Manter, r.Ignorar, r.Colisoes)
	// carimbo
	b.WriteString(`<g transform="rotate(-8 690 405)"><rect x="590" y="382" width="200" height="42" fill="none" stroke="#b3392e" stroke-width="3"/>` +
		`<text x="690" y="410" text-anchor="middle" font-family="Georgia,serif" font-size="17" font-weight="bold" fill="#b3392e">TRIADO · DRY-RUN</text></g>` + "\n")
	b.WriteString(`<text x="40" y="438" font-family="Georgia,serif" font-size="12" fill="#d8bd8f">nada foi movido: o plano é reversível e aplicar exige confirmação explícita</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
