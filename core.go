package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Regras de triagem. IdadeDias=0 desliga a regra de idade.
type Regras struct {
	IdadeDias   int   `json:"idadeDias"`
	GrandeBytes int64 `json:"grandeBytes"`
}

func RegrasPadrao() Regras { return Regras{IdadeDias: 90, GrandeBytes: 500_000_000} }

// Entrada é um item solto no topo da pasta (arquivo, pasta ou link).
type Entrada struct {
	Nome       string
	Tamanho    int64
	Modificado time.Time
	EhDir      bool
	Symlink    bool
}

type Item struct {
	De           string `json:"de"`
	Para         string `json:"para,omitempty"`
	Categoria    string `json:"categoria"`
	Acao         string `json:"acao"` // mover | manter | ignorar
	Motivo       string `json:"motivo"`
	Tamanho      int64  `json:"tamanho"`
	ModificadoEm string `json:"modificadoEm"`
	Colisao      bool   `json:"colisao,omitempty"`
}

type Resumo struct {
	Total        int            `json:"total"`
	Mover        int            `json:"mover"`
	Manter       int            `json:"manter"`
	Ignorar      int            `json:"ignorar"`
	Colisoes     int            `json:"colisoes"`
	BytesMover   int64          `json:"bytesMover"`
	PorCategoria map[string]int `json:"porCategoria"`
}

// Plano é o manifesto reversível: aplicar move De->Para, desfazer o contrário.
type Plano struct {
	Ferramenta string `json:"ferramenta"`
	Versao     int    `json:"versao"`
	Raiz       string `json:"raiz"`
	CriadoEm   string `json:"criadoEm"`
	Regras     Regras `json:"regras"`
	Itens      []Item `json:"itens"`
	Resumo     Resumo `json:"resumo"`
}

var categorias = map[string]string{
	// Documentos
	"pdf": "Documentos", "doc": "Documentos", "docx": "Documentos", "odt": "Documentos",
	"txt": "Documentos", "md": "Documentos", "rtf": "Documentos", "xls": "Documentos",
	"xlsx": "Documentos", "ods": "Documentos", "ppt": "Documentos", "pptx": "Documentos",
	"odp": "Documentos", "csv": "Documentos", "epub": "Documentos",
	// Imagens
	"jpg": "Imagens", "jpeg": "Imagens", "png": "Imagens", "gif": "Imagens",
	"webp": "Imagens", "svg": "Imagens", "bmp": "Imagens", "heic": "Imagens", "tiff": "Imagens",
	// Vídeo
	"mp4": "Vídeo", "mkv": "Vídeo", "mov": "Vídeo", "avi": "Vídeo", "webm": "Vídeo",
	// Áudio
	"mp3": "Áudio", "wav": "Áudio", "flac": "Áudio", "ogg": "Áudio", "m4a": "Áudio", "opus": "Áudio",
	// Pacotes (compactados)
	"zip": "Pacotes", "tar": "Pacotes", "gz": "Pacotes", "bz2": "Pacotes", "xz": "Pacotes",
	"7z": "Pacotes", "rar": "Pacotes", "zst": "Pacotes",
	"tar.gz": "Pacotes", "tar.bz2": "Pacotes", "tar.xz": "Pacotes", "tar.zst": "Pacotes",
	// Programas (instaladores)
	"exe": "Programas", "msi": "Programas", "dmg": "Programas", "pkg": "Programas",
	"deb": "Programas", "rpm": "Programas", "iso": "Programas", "appimage": "Programas",
	// Código
	"go": "Código", "py": "Código", "js": "Código", "ts": "Código", "java": "Código",
	"c": "Código", "cpp": "Código", "h": "Código", "rs": "Código", "json": "Código",
	"yaml": "Código", "yml": "Código", "toml": "Código", "sh": "Código",
}

var incompletos = []string{".crdownload", ".part", ".download", ".partial"}

// extensao devolve a extensão útil (".tar.gz" conta como uma só) sem o ponto.
func extensao(nome string) string {
	baixo := strings.ToLower(nome)
	for _, dupla := range []string{".tar.gz", ".tar.bz2", ".tar.xz", ".tar.zst"} {
		if strings.HasSuffix(baixo, dupla) {
			return dupla[1:]
		}
	}
	ext := filepath.Ext(baixo)
	return strings.TrimPrefix(ext, ".")
}

func CategoriaDe(nome string) string {
	baixo := strings.ToLower(nome)
	for _, suf := range incompletos {
		if strings.HasSuffix(baixo, suf) {
			return "Incompletos"
		}
	}
	if cat, ok := categorias[extensao(nome)]; ok {
		return cat
	}
	return "Outros"
}

// nomeLivre resolve colisão sem sobrescrever: "a.pdf" -> "a (2).pdf".
func nomeLivre(destino string, ocupados map[string]bool) (string, bool) {
	if !ocupados[destino] {
		return destino, false
	}
	dir, base := filepath.Split(destino)
	ext := extensao(base)
	tronco := base
	sufixo := ""
	if ext != "" {
		sufixo = "." + ext
		tronco = base[:len(base)-len(sufixo)]
	}
	for n := 2; ; n++ {
		candidato := fmt.Sprintf("%s%s (%d)%s", dir, tronco, n, sufixo)
		if !ocupados[candidato] {
			return candidato, true
		}
	}
}

// Planejar monta o plano (dry-run puro: não toca no disco).
// existentes são caminhos relativos já ocupados dentro da raiz.
func Planejar(raiz string, entradas []Entrada, existentes map[string]bool, regras Regras, agora time.Time) Plano {
	ordenadas := append([]Entrada(nil), entradas...)
	sort.Slice(ordenadas, func(i, j int) bool {
		a, b := strings.ToLower(ordenadas[i].Nome), strings.ToLower(ordenadas[j].Nome)
		if a != b {
			return a < b
		}
		return ordenadas[i].Nome < ordenadas[j].Nome
	})
	ocupados := map[string]bool{}
	for p := range existentes {
		ocupados[filepath.ToSlash(p)] = true
	}
	plano := Plano{
		Ferramenta: "ARA 485 ArrumaDownloads", Versao: 1, Raiz: raiz,
		CriadoEm: agora.UTC().Format(time.RFC3339), Regras: regras,
	}
	plano.Resumo.PorCategoria = map[string]int{}
	for _, e := range ordenadas {
		item := Item{De: e.Nome, Tamanho: e.Tamanho,
			ModificadoEm: e.Modificado.UTC().Format(time.RFC3339)}
		switch {
		case strings.HasPrefix(e.Nome, "."):
			item.Categoria, item.Acao = "Ocultos", "ignorar"
			item.Motivo = "arquivo oculto: a triagem não mexe"
		case e.Symlink:
			item.Categoria, item.Acao = "Links", "ignorar"
			item.Motivo = "link simbólico: não segue nem move"
		case e.EhDir:
			item.Categoria, item.Acao = "Pastas", "ignorar"
			item.Motivo = "pasta: só arquivos soltos no topo entram na triagem"
		default:
			item.Categoria = CategoriaDe(e.Nome)
			if item.Categoria == "Incompletos" {
				item.Acao, item.Para = "manter", e.Nome
				item.Motivo = "download ainda incompleto: fica onde está"
				break
			}
			idadeDias := int(agora.Sub(e.Modificado).Hours() / 24)
			sub, porque := "", ""
			switch {
			case regras.GrandeBytes > 0 && e.Tamanho >= regras.GrandeBytes:
				sub = "Grandes"
				porque = fmt.Sprintf("grande (%s ≥ %s)", FmtTamanho(e.Tamanho), FmtTamanho(regras.GrandeBytes))
			case regras.IdadeDias > 0 && idadeDias > regras.IdadeDias:
				sub = "Antigos"
				porque = fmt.Sprintf("antigo (%d dias > %d)", idadeDias, regras.IdadeDias)
			}
			destino := item.Categoria + "/" + e.Nome
			motivo := "tipo " + rotuloExt(e.Nome) + " → escaninho " + item.Categoria
			if sub != "" {
				destino = item.Categoria + "/" + sub + "/" + e.Nome
				motivo += ", " + porque + " → " + sub
			}
			livre, colidiu := nomeLivre(destino, ocupados)
			if colidiu {
				motivo += "; destino já ocupado, renomeado para não sobrescrever"
				item.Colisao = true
				plano.Resumo.Colisoes++
			}
			ocupados[livre] = true
			item.Acao, item.Para, item.Motivo = "mover", livre, motivo
		}
		plano.Itens = append(plano.Itens, item)
		plano.Resumo.Total++
		switch item.Acao {
		case "mover":
			plano.Resumo.Mover++
			plano.Resumo.BytesMover += item.Tamanho
			plano.Resumo.PorCategoria[item.Categoria]++
		case "manter":
			plano.Resumo.Manter++
		case "ignorar":
			plano.Resumo.Ignorar++
		}
	}
	return plano
}

func rotuloExt(nome string) string {
	if ext := extensao(nome); ext != "" {
		return "." + ext
	}
	return "sem extensão"
}

// Escanear lê o topo da pasta e os destinos já ocupados (até 3 níveis).
func Escanear(raiz string, regras Regras, agora time.Time) (Plano, error) {
	info, err := os.Stat(raiz)
	if err != nil {
		return Plano{}, err
	}
	if !info.IsDir() {
		return Plano{}, fmt.Errorf("%s não é uma pasta", raiz)
	}
	entradasDir, err := os.ReadDir(raiz)
	if err != nil {
		return Plano{}, err
	}
	var entradas []Entrada
	for _, de := range entradasDir {
		fi, err := de.Info() // Info segue link; Lstat abaixo corrige
		if err != nil {
			continue
		}
		e := Entrada{Nome: de.Name(), Tamanho: fi.Size(), Modificado: fi.ModTime(), EhDir: de.IsDir()}
		if de.Type()&fs.ModeSymlink != 0 {
			e.Symlink = true
			if li, err := os.Lstat(filepath.Join(raiz, de.Name())); err == nil {
				e.Tamanho, e.Modificado = li.Size(), li.ModTime()
			}
		}
		entradas = append(entradas, e)
	}
	existentes := map[string]bool{}
	_ = filepath.WalkDir(raiz, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, rerr := filepath.Rel(raiz, p)
		if rerr != nil || rel == "." {
			return nil
		}
		if strings.Count(rel, string(filepath.Separator)) >= 3 {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		existentes[filepath.ToSlash(rel)] = true
		return nil
	})
	return Planejar(raiz, entradas, existentes, regras, agora), nil
}

func SalvarManifesto(plano Plano, caminho string) error {
	dados, err := json.MarshalIndent(plano, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(caminho, append(dados, '\n'), 0o644)
}

func LerManifesto(caminho string) (Plano, error) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return Plano{}, err
	}
	var plano Plano
	if err := json.Unmarshal(dados, &plano); err != nil {
		return Plano{}, fmt.Errorf("manifesto inválido: %w", err)
	}
	if plano.Versao != 1 || plano.Raiz == "" {
		return Plano{}, fmt.Errorf("manifesto inválido: versão ou raiz ausente")
	}
	return plano, nil
}

// dentroDaRaiz valida caminho relativo do manifesto (sem fuga da raiz).
func dentroDaRaiz(rel string) bool {
	if rel == "" || filepath.IsAbs(rel) {
		return false
	}
	limpo := filepath.Clean(filepath.FromSlash(rel))
	return limpo != "." && !strings.HasPrefix(limpo, ".."+string(filepath.Separator)) && limpo != ".."
}

type Resultado struct {
	De, Para, Estado, Detalhe string
}

// Executar aplica (desfazer=false) ou desfaz o plano. Exige confirmação
// explícita, nunca apaga e nunca sobrescreve: destino ocupado = pulado.
func Executar(plano Plano, desfazer, confirmar bool) ([]Resultado, error) {
	if !confirmar {
		return nil, fmt.Errorf("recusado: aplicar/desfazer exige --confirmar explícito (o plano sozinho é só dry-run)")
	}
	itens := plano.Itens
	if desfazer {
		itens = append([]Item(nil), plano.Itens...)
		for i, j := 0, len(itens)-1; i < j; i, j = i+1, j-1 {
			itens[i], itens[j] = itens[j], itens[i]
		}
	}
	var resultados []Resultado
	falhas := 0
	for _, item := range itens {
		if item.Acao != "mover" {
			continue
		}
		de, para := item.De, item.Para
		if desfazer {
			de, para = item.Para, item.De
		}
		r := Resultado{De: de, Para: para}
		if !dentroDaRaiz(de) || !dentroDaRaiz(para) {
			r.Estado, r.Detalhe = "recusado", "caminho fora da raiz no manifesto"
			falhas++
			resultados = append(resultados, r)
			continue
		}
		origem := filepath.Join(plano.Raiz, filepath.FromSlash(de))
		destino := filepath.Join(plano.Raiz, filepath.FromSlash(para))
		if _, err := os.Lstat(origem); err != nil {
			r.Estado, r.Detalhe = "pulado", "origem não existe mais"
			falhas++
			resultados = append(resultados, r)
			continue
		}
		if _, err := os.Lstat(destino); err == nil {
			r.Estado, r.Detalhe = "pulado", "destino já ocupado: nada é sobrescrito"
			falhas++
			resultados = append(resultados, r)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
			r.Estado, r.Detalhe = "erro", err.Error()
			falhas++
			resultados = append(resultados, r)
			continue
		}
		if err := os.Rename(origem, destino); err != nil {
			r.Estado, r.Detalhe = "erro", err.Error()
			falhas++
		} else {
			r.Estado = "movido"
		}
		resultados = append(resultados, r)
	}
	if desfazer {
		// Remove escaninhos que ficaram vazios (só se vazios; nunca apaga arquivo).
		vistos := map[string]bool{}
		var dirs []string
		for _, item := range plano.Itens {
			if item.Acao != "mover" {
				continue
			}
			for dir := filepath.Dir(filepath.FromSlash(item.Para)); dir != "."; dir = filepath.Dir(dir) {
				if !vistos[dir] {
					vistos[dir] = true
					dirs = append(dirs, dir)
				}
			}
		}
		sort.Slice(dirs, func(i, j int) bool { // do mais fundo para o mais raso
			return strings.Count(dirs[i], string(filepath.Separator)) >
				strings.Count(dirs[j], string(filepath.Separator))
		})
		for _, dir := range dirs {
			_ = os.Remove(filepath.Join(plano.Raiz, dir)) // falha se não vazio: ok
		}
	}
	if falhas > 0 {
		return resultados, fmt.Errorf("%d item(ns) não movido(s); o resto foi feito e o manifesto continua valendo para desfazer", falhas)
	}
	return resultados, nil
}

func FmtTamanho(n int64) string {
	switch {
	case n >= 1_000_000_000:
		return strings.Replace(fmt.Sprintf("%.2f GB", float64(n)/1e9), ".", ",", 1)
	case n >= 1_000_000:
		return strings.Replace(fmt.Sprintf("%.1f MB", float64(n)/1e6), ".", ",", 1)
	case n >= 1_000:
		return strings.Replace(fmt.Sprintf("%.1f KB", float64(n)/1e3), ".", ",", 1)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

// CategoriasOrdenadas: ordem fixa dos escaninhos na parede.
func CategoriasOrdenadas() []string {
	return []string{"Documentos", "Imagens", "Vídeo", "Áudio", "Pacotes", "Programas", "Código", "Outros"}
}
