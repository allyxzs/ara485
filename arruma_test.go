package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var agoraTeste = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

func entrada(nome string, bytes int64, dias int) Entrada {
	return Entrada{Nome: nome, Tamanho: bytes, Modificado: agoraTeste.AddDate(0, 0, -dias)}
}

func TestCategorias(t *testing.T) {
	casos := map[string]string{
		"a.PDF": "Documentos", "foto.HEIC": "Imagens", "filme.mkv": "Vídeo",
		"som.flac": "Áudio", "fonte.tar.gz": "Pacotes", "setup.msi": "Programas",
		"main.go": "Código", "misterio.xyz": "Outros", "sem-ext": "Outros",
		"filme.mkv.crdownload": "Incompletos", "x.zip.part": "Incompletos",
	}
	for nome, quer := range casos {
		if got := CategoriaDe(nome); got != quer {
			t.Errorf("CategoriaDe(%q)=%q, quer %q", nome, got, quer)
		}
	}
}

func TestDemoAncoras(t *testing.T) {
	p := PlanoDemo()
	r := p.Resumo
	if r.Total != 14 || r.Mover != 12 || r.Manter != 1 || r.Ignorar != 1 || r.Colisoes != 1 {
		t.Fatalf("resumo demo inesperado: %+v", r)
	}
	// soma manual dos 12 a mover
	esperado := int64(2_400_000 + 850_000 + 4_200_000 + 620_000 + 180_000_000 +
		2_500_000_000 + 9_800_000 + 780_000_000 + 96_000 + 12_000 + 4_000 + 45_000_000)
	if r.BytesMover != esperado {
		t.Fatalf("bytesMover=%d, quer %d", r.BytesMover, esperado)
	}
	querCat := map[string]int{"Documentos": 3, "Imagens": 2, "Vídeo": 1, "Áudio": 1,
		"Pacotes": 2, "Programas": 1, "Código": 1, "Outros": 1}
	for c, n := range querCat {
		if r.PorCategoria[c] != n {
			t.Errorf("categoria %s=%d, quer %d", c, r.PorCategoria[c], n)
		}
	}
	destinos := map[string]string{}
	for _, i := range p.Itens {
		destinos[i.De] = i.Para
	}
	querDest := map[string]string{
		"relatorio-final.pdf":   "Documentos/relatorio-final (2).pdf", // colisão
		"contrato-assinado.pdf": "Documentos/Antigos/contrato-assinado.pdf",
		"backup-fotos.zip":      "Pacotes/Grandes/backup-fotos.zip", // grande vence antigo
		"fonte-antiga.tar.gz":   "Pacotes/Antigos/fonte-antiga.tar.gz",
		"aula-gravada.mp4":      "Vídeo/Grandes/aula-gravada.mp4",
		"filme.mkv.crdownload":  "filme.mkv.crdownload", // manter
	}
	for de, para := range querDest {
		if destinos[de] != para {
			t.Errorf("%s -> %q, quer %q", de, destinos[de], para)
		}
	}
}

func TestLimitesIdadeETamanho(t *testing.T) {
	regras := Regras{IdadeDias: 90, GrandeBytes: 100_000_000}
	p := Planejar("X", []Entrada{
		entrada("no-limite.pdf", 100_000_000, 0), // >= grande
		entrada("quase.pdf", 99_999_999, 90),     // 90 dias não é > 90
		entrada("velho.pdf", 10, 91),
	}, nil, regras, agoraTeste)
	dest := map[string]string{}
	for _, i := range p.Itens {
		dest[i.De] = i.Para
	}
	if dest["no-limite.pdf"] != "Documentos/Grandes/no-limite.pdf" {
		t.Errorf("limite grande: %q", dest["no-limite.pdf"])
	}
	if dest["quase.pdf"] != "Documentos/quase.pdf" {
		t.Errorf("90 dias exatos não é antigo: %q", dest["quase.pdf"])
	}
	if dest["velho.pdf"] != "Documentos/Antigos/velho.pdf" {
		t.Errorf("91 dias é antigo: %q", dest["velho.pdf"])
	}
	// idade desligada
	p2 := Planejar("X", []Entrada{entrada("velho.pdf", 10, 999)},
		nil, Regras{IdadeDias: 0, GrandeBytes: 0}, agoraTeste)
	if p2.Itens[0].Para != "Documentos/velho.pdf" {
		t.Errorf("regras desligadas: %q", p2.Itens[0].Para)
	}
}

func TestColisaoDuplaEExtensaoComposta(t *testing.T) {
	existentes := map[string]bool{
		"Documentos/a.pdf": true, "Documentos/a (2).pdf": true,
		"Pacotes/fonte.tar.gz": true,
	}
	p := Planejar("X", []Entrada{entrada("a.pdf", 1, 0), entrada("fonte.tar.gz", 1, 0)},
		existentes, RegrasPadrao(), agoraTeste)
	dest := map[string]string{}
	for _, i := range p.Itens {
		dest[i.De] = i.Para
	}
	if dest["a.pdf"] != "Documentos/a (3).pdf" {
		t.Errorf("colisão dupla: %q", dest["a.pdf"])
	}
	if dest["fonte.tar.gz"] != "Pacotes/fonte (2).tar.gz" {
		t.Errorf("extensão composta: %q", dest["fonte.tar.gz"])
	}
	if p.Resumo.Colisoes != 2 {
		t.Errorf("colisões=%d, quer 2", p.Resumo.Colisoes)
	}
}

func TestOcultoPastaELinkIgnorados(t *testing.T) {
	p := Planejar("X", []Entrada{
		entrada(".segredo.txt", 1, 0),
		{Nome: "subpasta", EhDir: true, Modificado: agoraTeste},
		{Nome: "atalho.pdf", Symlink: true, Modificado: agoraTeste},
	}, nil, RegrasPadrao(), agoraTeste)
	if p.Resumo.Ignorar != 3 || p.Resumo.Mover != 0 {
		t.Fatalf("resumo: %+v", p.Resumo)
	}
}

func TestDeterminismo(t *testing.T) {
	a, _ := json.Marshal(PlanoDemo())
	b, _ := json.Marshal(PlanoDemo())
	if string(a) != string(b) {
		t.Fatal("demo não determinística")
	}
	if GraficoSVG(PlanoDemo()) != GraficoSVG(PlanoDemo()) {
		t.Fatal("gráfico não determinístico")
	}
	svg := GraficoSVG(PlanoDemo())
	for _, trecho := range []string{"Documentos · 3", "TRIADO · DRY-RUN", "12 a mover"} {
		if !strings.Contains(svg, trecho) {
			t.Errorf("gráfico sem %q", trecho)
		}
	}
}

// monta pasta real temporária com idades controladas
func pastaReal(t *testing.T) string {
	t.Helper()
	raiz := t.TempDir()
	arquivos := map[string]int{"doc.pdf": 3, "velho.pdf": 200, "foto.jpg": 1, "x.crdownload": 0}
	for nome, dias := range arquivos {
		caminho := filepath.Join(raiz, nome)
		if err := os.WriteFile(caminho, []byte("conteudo "+nome), 0o644); err != nil {
			t.Fatal(err)
		}
		quando := agoraTeste.AddDate(0, 0, -dias)
		if err := os.Chtimes(caminho, quando, quando); err != nil {
			t.Fatal(err)
		}
	}
	// destino já ocupado
	if err := os.MkdirAll(filepath.Join(raiz, "Imagens"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(raiz, "Imagens", "foto.jpg"), []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	return raiz
}

func TestScanAplicarDesfazer(t *testing.T) {
	raiz := pastaReal(t)
	plano, err := Escanear(raiz, Regras{IdadeDias: 90, GrandeBytes: 100_000_000}, agoraTeste)
	if err != nil {
		t.Fatal(err)
	}
	// scan é dry-run: nada se mexeu
	if _, err := os.Stat(filepath.Join(raiz, "doc.pdf")); err != nil {
		t.Fatal("scan moveu arquivo!")
	}
	if plano.Resumo.Mover != 3 || plano.Resumo.Manter != 1 || plano.Resumo.Colisoes != 1 {
		t.Fatalf("resumo scan: %+v", plano.Resumo)
	}
	// sem confirmação: recusa e nada se mexe
	if _, err := Executar(plano, false, false); err == nil {
		t.Fatal("aplicar sem --confirmar devia recusar")
	}
	if _, err := os.Stat(filepath.Join(raiz, "doc.pdf")); err != nil {
		t.Fatal("recusa moveu arquivo!")
	}
	// manifesto ida e volta
	manifesto := filepath.Join(t.TempDir(), "plano.json")
	if err := SalvarManifesto(plano, manifesto); err != nil {
		t.Fatal(err)
	}
	lido, err := LerManifesto(manifesto)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Executar(lido, false, true); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"Documentos/doc.pdf", "Documentos/Antigos/velho.pdf",
		"Imagens/foto (2).jpg", "Imagens/foto.jpg", "x.crdownload"} {
		if _, err := os.Stat(filepath.Join(raiz, rel)); err != nil {
			t.Errorf("depois de aplicar falta %s", rel)
		}
	}
	conteudo, _ := os.ReadFile(filepath.Join(raiz, "Imagens", "foto.jpg"))
	if string(conteudo) != "original" {
		t.Fatal("sobrescreveu o destino ocupado!")
	}
	// desfazer volta tudo e remove escaninho vazio criado
	if _, err := Executar(lido, true, true); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"doc.pdf", "velho.pdf", "foto.jpg"} {
		if _, err := os.Stat(filepath.Join(raiz, rel)); err != nil {
			t.Errorf("depois de desfazer falta %s", rel)
		}
	}
	if _, err := os.Stat(filepath.Join(raiz, "Documentos")); !os.IsNotExist(err) {
		t.Error("escaninho Documentos vazio devia ter sido removido")
	}
	if _, err := os.Stat(filepath.Join(raiz, "Imagens", "foto.jpg")); err != nil {
		t.Error("Imagens pré-existente devia continuar")
	}
}

func TestAplicarNuncaSobrescreveDestinoNovo(t *testing.T) {
	raiz := pastaReal(t)
	plano, err := Escanear(raiz, RegrasPadrao(), agoraTeste)
	if err != nil {
		t.Fatal(err)
	}
	// alguém cria o destino depois do plano
	if err := os.MkdirAll(filepath.Join(raiz, "Documentos"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(raiz, "Documentos", "doc.pdf"), []byte("novo"), 0o644); err != nil {
		t.Fatal(err)
	}
	resultados, err := Executar(plano, false, true)
	if err == nil {
		t.Fatal("devia reportar o item pulado")
	}
	conteudo, _ := os.ReadFile(filepath.Join(raiz, "Documentos", "doc.pdf"))
	if string(conteudo) != "novo" {
		t.Fatal("sobrescreveu destino criado após o plano")
	}
	if _, err := os.Stat(filepath.Join(raiz, "doc.pdf")); err != nil {
		t.Fatal("origem pulada devia continuar no lugar")
	}
	pulados := 0
	for _, r := range resultados {
		if r.Estado == "pulado" {
			pulados++
		}
	}
	if pulados != 1 {
		t.Errorf("pulados=%d, quer 1 (%+v)", pulados, resultados)
	}
}

func TestManifestoComFugaRecusado(t *testing.T) {
	raiz := t.TempDir()
	plano := Plano{Versao: 1, Raiz: raiz, Itens: []Item{
		{De: "../fora.pdf", Para: "Documentos/fora.pdf", Acao: "mover"},
		{De: "a.pdf", Para: "/tmp/absoluto.pdf", Acao: "mover"},
	}}
	resultados, err := Executar(plano, false, true)
	if err == nil || len(resultados) != 2 {
		t.Fatalf("fuga devia falhar: %v %+v", err, resultados)
	}
	for _, r := range resultados {
		if r.Estado != "recusado" {
			t.Errorf("estado=%q, quer recusado", r.Estado)
		}
	}
}

func TestScanPastaInexistente(t *testing.T) {
	if _, err := Escanear(filepath.Join(t.TempDir(), "nada"), RegrasPadrao(), agoraTeste); err == nil {
		t.Fatal("pasta inexistente devia dar erro")
	}
}

func TestWebAPI(t *testing.T) {
	h := NovoHandler()
	casos := []struct {
		metodo, rota, corpo string
		quer                int
	}{
		{"GET", "/", "", 200},
		{"GET", "/api/saude", "", 200},
		{"GET", "/api/demo", "", 200},
		{"POST", "/api/demo", "{}", 405},
		{"GET", "/api/scan", "", 405},
		{"GET", "/nada", "", 404},
		{"POST", "/api/scan", `{}`, 400},
		{"POST", "/api/scan", `{quebrado`, 400},
		{"POST", "/api/scan", `{"pasta":"/nao/existe/485"}`, 400},
		{"POST", "/api/scan", `{"pasta":"/tmp","idadeDias":-1}`, 400},
		{"POST", "/api/scan", `{"pasta":"/tmp","grandeMB":0}`, 400},
	}
	for _, c := range casos {
		req := httptest.NewRequest(c.metodo, c.rota, strings.NewReader(c.corpo))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.quer {
			t.Errorf("%s %s = %d, quer %d", c.metodo, c.rota, rec.Code, c.quer)
		}
	}
	// scan válido em pasta temporária (dry-run)
	raiz := pastaReal(t)
	corpo, _ := json.Marshal(map[string]any{"pasta": raiz})
	req := httptest.NewRequest("POST", "/api/scan", strings.NewReader(string(corpo)))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("scan web = %d: %s", rec.Code, rec.Body.String())
	}
	var plano Plano
	if err := json.Unmarshal(rec.Body.Bytes(), &plano); err != nil {
		t.Fatal(err)
	}
	if plano.Resumo.Mover != 3 {
		t.Errorf("scan web mover=%d, quer 3", plano.Resumo.Mover)
	}
	if _, err := os.Stat(filepath.Join(raiz, "doc.pdf")); err != nil {
		t.Fatal("scan web moveu arquivo!")
	}
	// página é a parede de escaninhos, sem CDN
	req = httptest.NewRequest("GET", "/", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	pagina := rec.Body.String()
	for _, trecho := range []string{"escaninho", "TRIADO", "etiqueta"} {
		if !strings.Contains(pagina, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	if strings.Contains(pagina, "http://") || strings.Contains(pagina, "https://") {
		t.Error("página referencia recurso externo")
	}
}

func TestFmtTamanho(t *testing.T) {
	casos := map[int64]string{500: "500 B", 12_000: "12,0 KB", 2_400_000: "2,4 MB", 2_500_000_000: "2,50 GB"}
	for n, quer := range casos {
		if got := FmtTamanho(n); got != quer {
			t.Errorf("FmtTamanho(%d)=%q, quer %q", n, got, quer)
		}
	}
}
