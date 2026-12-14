# ARA 485 · ArrumaDownloads

![ARA 485 ArrumaDownloads em ação: envelopes entrando nos escaninhos de triagem até o carimbo TRIADO · DRY-RUN](assets/demo.gif)

![Logo do ARA 485](assets/logo.svg)

**Cada download no seu escaninho, sem apagar nada.**

O ArrumaDownloads é o agente especialista da família ARA 4xx que organiza a
pasta de downloads por **tipo, idade e tamanho** — como a triagem de correio
de antigamente: cada arquivo solto ganha um escaninho, uma etiqueta e um
carimbo. Ele roda 100% na sua máquina: **nenhuma rede, nenhum arquivo sai
daqui**, e a regra de ouro é simples — **primeiro o plano (dry-run), depois,
só com a sua confirmação explícita, a mudança. E tudo é reversível.**

## As regras da triagem

Só entram arquivos **soltos no topo** da pasta. Pastas, arquivos ocultos e
links simbólicos são ignorados (e listados como tal); download ainda
incompleto (`.crdownload`, `.part`, `.download`, `.partial`) fica onde está.

| Escaninho | Extensões (exemplos) |
|---|---|
| Documentos | pdf, docx, odt, txt, md, xlsx, pptx, csv, epub |
| Imagens | jpg, png, gif, webp, svg, heic |
| Vídeo | mp4, mkv, mov, webm |
| Áudio | mp3, wav, flac, ogg, m4a |
| Pacotes | zip, tar.gz, 7z, rar, xz |
| Programas | exe, msi, dmg, deb, iso, appimage |
| Código | go, py, js, ts, rs, json, yaml, sh |
| Outros | o resto, inclusive sem extensão |

Duas regras de prateleira, nesta ordem de prioridade:

1. **Grande** (≥ `--grande-mb`, padrão 500 MB) → `<Categoria>/Grandes/`
2. **Antigo** (> `--idade-dias`, padrão 90 dias; `0` desliga) → `<Categoria>/Antigos/`

**Colisão nunca sobrescreve:** se o destino já existe (ou dois arquivos
querem o mesmo lugar), o nome vira `relatorio-final (2).pdf`, `(3)`…

## Demo (pasta fictícia, relógio fixo)

```sh
./bin/ara485 demo
```

```text
ARA 485 ArrumaDownloads — demo fictícia (dry-run, relógio fixo 2026-12-14)
pasta: Downloads (demo fictícia) · regras: antigo > 90 dias, grande ≥ 100,0 MB
14 soltos · 12 a mover (3,52 GB) · 1 manter · 1 ignorar · 1 colisão renomeada

[ignorar] .oculto.txt
          arquivo oculto: a triagem não mexe
[mover]   aula-gravada.mp4 -> Vídeo/Grandes/aula-gravada.mp4 (780,0 MB)
          tipo .mp4 → escaninho Vídeo, grande (780,0 MB ≥ 100,0 MB) → Grandes
[mover]   backup-fotos.zip -> Pacotes/Grandes/backup-fotos.zip (2,50 GB)
          tipo .zip → escaninho Pacotes, grande (2,50 GB ≥ 100,0 MB) → Grandes
[mover]   captura-tela.png -> Imagens/captura-tela.png (620,0 KB)
          tipo .png → escaninho Imagens
[mover]   contrato-assinado.pdf -> Documentos/Antigos/contrato-assinado.pdf (850,0 KB)
          tipo .pdf → escaninho Documentos, antigo (200 dias > 90) → Antigos
[manter]  filme.mkv.crdownload (300,0 MB)
          download ainda incompleto: fica onde está
[mover]   fonte-antiga.tar.gz -> Pacotes/Antigos/fonte-antiga.tar.gz (45,0 MB)
          tipo .tar.gz → escaninho Pacotes, antigo (400 dias > 90) → Antigos
[mover]   foto-praia.jpg -> Imagens/foto-praia.jpg (4,2 MB)
          tipo .jpg → escaninho Imagens
[mover]   instalador-editor.exe -> Programas/Grandes/instalador-editor.exe (180,0 MB)
          tipo .exe → escaninho Programas, grande (180,0 MB ≥ 100,0 MB) → Grandes
[mover]   musica-ao-vivo.mp3 -> Áudio/musica-ao-vivo.mp3 (9,8 MB)
          tipo .mp3 → escaninho Áudio
[mover]   notas-sem-extensao -> Outros/notas-sem-extensao (4,0 KB)
          tipo sem extensão → escaninho Outros
[mover]   planilha-orcamento.xlsx -> Documentos/planilha-orcamento.xlsx (96,0 KB)
          tipo .xlsx → escaninho Documentos
[mover]   relatorio-final.pdf -> Documentos/relatorio-final (2).pdf (2,4 MB)
          tipo .pdf → escaninho Documentos; destino já ocupado, renomeado para não sobrescrever
[mover]   script-limpeza.py -> Código/script-limpeza.py (12,0 KB)
          tipo .py → escaninho Código

escaninhos: Documentos 3 · Imagens 2 · Vídeo 1 · Áudio 1 · Pacotes 2 · Programas 1 · Código 1 · Outros 1 ·
carimbo: TRIADO · DRY-RUN — aplicar só com manifesto + --confirmar; desfazer volta tudo.
```

São **14 soltos, 12 a mover (3,52 GB), 1 manter, 1 ignorar e 1 colisão
renomeada** — repare que o `backup-fotos.zip` é antigo *e* grande, e a regra
do tamanho vence; e que já havia um `relatorio-final.pdf` no escaninho, então
o novo entra como `(2)`, sem tocar no antigo.

![Print da parede de escaninhos com os envelopes da demo](assets/print.png)

![Gráfico dos escaninhos da demo por categoria](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+ (stdlib apenas, `go.mod` sem dependências). O
lançador compila o binário na primeira chamada.

```sh
./bin/ara485 demo                                   # triagem fictícia
./bin/ara485 scan ~/Downloads                       # plano dry-run (não move nada)
./bin/ara485 scan ~/Downloads --manifesto plano.json
./bin/ara485 scan ~/Downloads --idade-dias 30 --grande-mb 200 --json
./bin/ara485 aplicar plano.json --confirmar         # move de verdade
./bin/ara485 desfazer plano.json --confirmar        # volta tudo ao lugar
./bin/ara485 grafico assets/grafico.svg
./bin/ara485 serve                                  # http://127.0.0.1:4850
./bin/ara485 help
```

O fluxo seguro é sempre o mesmo: **scan → ler o plano → aplicar com
`--confirmar` → (se arrepender) desfazer com o mesmo manifesto**. Sem
`--confirmar`, aplicar/desfazer recusam e nada se mexe. Na aplicação, se um
destino tiver sido ocupado depois do plano, aquele item é **pulado** (nunca
sobrescrito) e o resto continua; o manifesto segue valendo para desfazer o
que foi movido. Ao desfazer, escaninhos que ficaram vazios são removidos —
arquivo nenhum é apagado, nunca.

Experimente sem risco na pasta de exemplo:

```sh
./bin/ara485 scan exemplo/downloads
# 4 soltos · 4 a mover (139 B) — Documentos 2 · Pacotes 1 · Código 1
```

## Web e API (só nesta máquina)

`serve` sobe a parede de escaninhos em **127.0.0.1:4850** — madeira,
etiquetas manuscritas, envelopes e carimbo, tudo desenhado à mão em CSS,
sem fontes nem CDN externos (funciona offline). A web **só planeja**:
aplicar/desfazer é exclusivo do CLI com `--confirmar`.

| Rota | Método | O que faz |
|---|---|---|
| `/` | GET | parede de escaninhos (começa com a demo) |
| `/api/saude` | GET | `{"ok":true,...}` |
| `/api/demo` | GET | plano da demo em JSON |
| `/api/scan` | POST | `{"pasta":"/home/voce/Downloads","idadeDias":90,"grandeMB":500}` → plano dry-run |

Erros em JSON: `400` (pedido inválido/pasta inexistente), `404` (rota
desconhecida), `405` (método errado).

## O manifesto (plano reversível)

`--manifesto plano.json` grava raiz, regras, data e cada item
(`de`, `para`, categoria, ação, motivo, tamanho). É esse arquivo que
`aplicar` e `desfazer` leem — caminhos que tentem fugir da raiz
(`../`, absolutos) são recusados item a item.

## Testes

```sh
make test    # go vet + go test
make check   # testes + gráfico byte a byte + demo
```

12 testes cobrem: categorias (inclusive `.tar.gz` e incompletos), âncoras da
demo, limites exatos de idade/tamanho, colisão dupla e com extensão
composta, ocultos/pastas/links, determinismo (demo e gráfico), scan real em
pasta temporária com idades controladas, recusa sem `--confirmar`,
aplicar→desfazer com volta completa, destino ocupado após o plano,
manifesto com fuga de raiz, pasta inexistente e a API (200/400/404/405).

## Estrutura

```text
bin/ara485          lançador (compila o Go na primeira chamada)
main.go             CLI: demo, scan, aplicar, desfazer, grafico, serve, help
core.go             regras, plano/manifesto, aplicar/desfazer seguros
demo.go             pasta fictícia determinística (relógio fixo)
grafico.go          SVG dos escaninhos, gerado pelo próprio código
web.go / pagina.go  servidor 127.0.0.1:4850 e a parede de escaninhos
arruma_test.go      12 testes
exemplo/downloads/  pastinha para experimentar o scan
tools/make_assets.py  gera print.png e demo.gif da saída real da demo
assets/             logo.svg, demo.gif, print.png, grafico.svg
```

## Limitações honestas

- Só o **topo** da pasta é triado; subpastas existentes não são reorganizadas
  (de propósito: o plano fica fácil de conferir).
- A categoria vem da **extensão**, não do conteúdo — um `.pdf` renomeado
  engana a triagem.
- Idade é a data de modificação do arquivo; copiar a pasta pode "rejuvenescer"
  tudo.
- Mover é `rename` dentro da mesma pasta; o manifesto guarda a raiz como foi
  informada — se você renomear/mover a pasta depois, ajuste o `raiz` no JSON
  antes de desfazer.
- Sem regras personalizadas por nome/padrão nesta versão: tipo, idade e
  tamanho apenas.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
