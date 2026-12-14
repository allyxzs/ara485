#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) a partir da saída
real de `./bin/ara485 demo --json`: a parede de escaninhos de triagem
com os envelopes da demo entrando um a um e o carimbo no fim."""
import json
import math
import subprocess
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
W, H = 820, 460
CATS = ["Documentos", "Imagens", "Vídeo", "Áudio", "Pacotes", "Programas", "Código", "Outros"]

MADEIRA = (90, 61, 36)
MADEIRA_ESCURA = (46, 29, 14)
TABUA = (74, 48, 24)
MOLDURA = (138, 97, 54)
PAPEL = (246, 234, 210)
ETIQUETA = (251, 243, 221)
TINTA = (74, 48, 24)
OURO = (201, 162, 39)
CARIMBO = (179, 57, 46)


def fonte(tamanho, negrito=False, serif=True):
    base = "/usr/share/fonts/truetype/dejavu/"
    nome = ("DejaVuSerif-Bold.ttf" if negrito else "DejaVuSerif.ttf") if serif \
        else ("DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf")
    return ImageFont.truetype(base + nome, tamanho)


def tamanho(n):
    if n >= 1e9:
        return f"{n/1e9:.2f} GB".replace(".", ",")
    if n >= 1e6:
        return f"{n/1e6:.1f} MB".replace(".", ",")
    if n >= 1e3:
        return f"{n/1e3:.1f} KB".replace(".", ",")
    return f"{n} B"


def celula(i):
    col, lin = i % 4, i // 4
    return 40 + col * 192, 112 + lin * 128


def envelope(d, x, y, w=118, h=52, rotulo=None):
    d.rectangle([x, y, x + w, y + h], fill=PAPEL, outline=(201, 180, 137), width=2)
    d.line([x, y, x + w // 2, y + h // 2, x + w, y], fill=(201, 180, 137), width=2)
    if rotulo:
        d.text((x + 6, y + h - 17), rotulo[:17], font=fonte(10, serif=False), fill=TINTA)


def desenhar(plano, revelados, carimbo):
    """revelados: quantos itens 'mover' já entraram nos escaninhos."""
    img = Image.new("RGB", (W, H), MADEIRA)
    d = ImageDraw.Draw(img)
    for y in range(0, H, 46):
        d.rectangle([0, y, W, y + 3], fill=TABUA)
    # placa de latão
    d.rounded_rectangle([215, 14, 605, 58], radius=6, fill=OURO, outline=(138, 109, 20), width=3)
    d.text((410, 36), "ARA 485 · ArrumaDownloads", font=fonte(20, True),
           fill=(58, 42, 16), anchor="mm")
    d.text((410, 76), "cada download no seu escaninho, sem apagar nada",
           font=fonte(14), fill=(243, 226, 194), anchor="mm")
    d.text((410, 96), "triagem da demo fictícia — dry-run, manifesto reversível",
           font=fonte(12), fill=(216, 189, 143), anchor="mm")

    mover = [i for i in plano["itens"] if i["acao"] == "mover"]
    visiveis = mover[:revelados]
    for idx, cat in enumerate(CATS):
        x, y = celula(idx)
        d.rectangle([x, y, x + 176, y + 112], fill=MADEIRA_ESCURA, outline=MOLDURA, width=7)
        itens = [i for i in visiveis if i["categoria"] == cat]
        total = plano["resumo"]["porCategoria"].get(cat, 0)
        # etiqueta manuscrita (levemente torta)
        etiqueta = Image.new("RGBA", (132, 28), (0, 0, 0, 0))
        ed = ImageDraw.Draw(etiqueta)
        ed.rectangle([0, 0, 131, 27], fill=ETIQUETA)
        ed.text((66, 14), f"{cat} · {len(itens)}/{total}", font=fonte(14),
                fill=TINTA, anchor="mm")
        etiqueta = etiqueta.rotate(2 if idx % 2 == 0 else -1.6, expand=True,
                                   resample=Image.BICUBIC)
        img.paste(etiqueta, (x + 22, y + 6), etiqueta)
        d = ImageDraw.Draw(img)
        for k, item in enumerate(itens[:3]):
            envelope(d, x + 16 + k * 16, y + 46 - k * 6,
                     rotulo=item["de"] if k == len(itens[:3]) - 1 else None)

    r = plano["resumo"]
    d.text((40, 386),
           f"{r['total']} soltos · {r['mover']} a mover ({tamanho(r['bytesMover'])}) · "
           f"{r['manter']} manter · {r['ignorar']} ignorar · {r['colisoes']} colisão renomeada",
           font=fonte(15), fill=(243, 226, 194))
    d.text((40, 414), "nada foi movido: aplicar só com manifesto + --confirmar",
           font=fonte(12), fill=(216, 189, 143))
    d.text((40, 436), "127.0.0.1:4850 · 100% local · Go stdlib",
           font=fonte(11), fill=(180, 150, 105))
    if carimbo:
        selo = Image.new("RGBA", (230, 52), (0, 0, 0, 0))
        sd = ImageDraw.Draw(selo)
        sd.rectangle([3, 3, 226, 48], outline=CARIMBO + (255,), width=4)
        sd.text((115, 26), "TRIADO · DRY-RUN", font=fonte(19, True),
                fill=CARIMBO + (255,), anchor="mm")
        selo = selo.rotate(8, expand=True, resample=Image.BICUBIC)
        img.paste(selo, (548, 372), selo)
    return img


def main():
    saida = subprocess.run([str(RAIZ / "bin" / "ara485"), "demo", "--json"],
                           capture_output=True, text=True, check=True).stdout
    plano = json.loads(saida)
    total_mover = plano["resumo"]["mover"]
    print_img = desenhar(plano, total_mover, carimbo=True)
    print_img.save(RAIZ / "assets" / "print.png")

    quadros = []
    passos = list(range(0, total_mover + 1, 2))  # envelopes entrando
    for n in passos:
        quadros.append(desenhar(plano, n, carimbo=False))
    for _ in range(4):  # carimbo pousa e fica
        quadros.append(desenhar(plano, total_mover, carimbo=True))
    quadros[0].save(RAIZ / "assets" / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=420, loop=0)
    print(f"print.png e demo.gif gerados ({len(quadros)} quadros, {total_mover} a mover)")


if __name__ == "__main__":
    main()
