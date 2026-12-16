#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 848 (mesa do restaurador)."""
import os
import random
from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
F = "/usr/share/fonts/truetype/dejavu/DejaVuSans%s.ttf"
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif%s.ttf"


def fonte(tam, negrito=False, serif=False):
    base = SERIF if serif else F
    return ImageFont.truetype(base % ("-Bold" if negrito else ""), tam)


def cena(d, x, y, w, h, restaurada, corte=1.0):
    """Desenha a cena; à esquerda do corte, versão antiga com danos."""
    antiga = {"ceu": "#d8c8a8", "casa": "#b89a78", "telh": "#8a6a52", "arv": "#9a9a72",
              "chao": "#c4ac84", "pele": "#c8a888", "r1": "#a88878", "r2": "#8a8a8a"}
    nova = {"ceu": "#7fb2d9", "casa": "#f2e3c2", "telh": "#b0533a", "arv": "#4a7c43",
            "chao": "#7a9a52", "pele": "#c98a5e", "r1": "#b03a3a", "r2": "#2e5a8e"}
    for pal, x0, x1 in [(antiga, x, x + w * corte), (nova, x + w * corte, x + w)]:
        if x1 <= x0:
            continue
        d.rectangle([x0, y, x1, y + h], fill=pal["ceu"])
    # formas simplificadas sobre as duas faixas (recorte visual grosseiro)
    def faixa(cor_antiga, cor_nova, caixa, forma="rect"):
        for cor, x0, x1 in [(cor_antiga, x, x + w * corte), (cor_nova, x + w * corte, x + w)]:
            cx0, cx1 = max(caixa[0], x0), min(caixa[2], x1)
            if cx1 <= cx0:
                continue
            if forma == "ellipse":
                d.ellipse([caixa[0], caixa[1], caixa[2], caixa[3]], fill=cor)
                d.rectangle([x0 if cor == cor_antiga else caixa[0], caixa[1],
                             x1 if cor == cor_antiga else caixa[2], caixa[3]], fill=None)
            else:
                d.rectangle([cx0, caixa[1], cx1, caixa[3]], fill=cor)

    faixa(antiga["chao"], nova["chao"], [x, y + h * 0.75, x + w, y + h])
    faixa(antiga["casa"], nova["casa"], [x + w * 0.1, y + h * 0.4, x + w * 0.48, y + h * 0.75])
    d.polygon([(x + w * 0.08, y + h * 0.42), (x + w * 0.29, y + h * 0.24), (x + w * 0.5, y + h * 0.42)],
              fill=antiga["telh"] if corte > 0.3 else nova["telh"])
    d.ellipse([x + w * 0.66, y + h * 0.28, x + w * 0.9, y + h * 0.62],
              fill=antiga["arv"] if corte > 0.78 else nova["arv"])
    for i, chave in enumerate(["r1", "r2"]):
        cx = x + w * (0.56 + i * 0.14)
        pal = antiga if cx < x + w * corte else nova
        d.ellipse([cx - 13, y + h * 0.55, cx + 13, y + h * 0.55 + 26], fill=pal["pele"])
        d.rounded_rectangle([cx - 15, y + h * 0.55 + 26, cx + 15, y + h * 0.92], 6, fill=pal[chave])
    if corte > 0:
        # danos na parte antiga
        rng = random.Random(848)
        for _ in range(26):
            px = rng.uniform(x + 8, x + w * corte - 8)
            py = rng.uniform(y + 8, y + h - 8)
            d.ellipse([px, py, px + 3, py + 3], fill="#fff8e8")
        d.line([x + w * 0.3, y + h * 0.2, x + w * 0.48, y + h * 0.5], fill="#f4ecd8", width=3)
        d.ellipse([x + w * 0.06, y + h * 0.66, x + w * 0.3, y + h * 0.94], fill="#a8763e")
        d.line([x + w * 0.55, y, x + w * 0.58, y + h], fill="#f4ecd8", width=3)
    # linha do corte
    if 0 < corte < 1:
        d.line([x + w * corte, y, x + w * corte, y + h], fill="#ffd27a", width=4)


def quadro(corte, lupa_x=0.62):
    img = Image.new("RGB", (960, 600), "#5d4028")
    d = ImageDraw.Draw(img)
    for i in range(0, 960, 96):  # tábuas da mesa
        d.line([i, 0, i, 600], fill="#543a24", width=3)
    d.text((36, 24), "Mesa do Restaurador · ARA 848", font=fonte(29, True, serif=True), fill="#f2e3c2")
    d.text((742, 32), "127.0.0.1:8480", font=fonte(17), fill="#d8c8a8")
    # foto com moldura de papel
    d.rounded_rectangle([44, 78, 624, 492], 4, fill="#efe6d0")
    cena(d, 64, 98, 540, 330, True, corte)
    d.text((334, 452), "família no quintal da casa da vó, 1962", font=fonte(18, serif=True),
           fill="#6a5638", anchor="mm")
    # lupa
    lx, ly, r = 64 + 540 * lupa_x, 240, 78
    d.ellipse([lx - r, ly - r, lx + r, ly + r], outline="#8a6a3a", width=10)
    d.line([lx + r * 0.7, ly + r * 0.7, lx + r * 1.45, ly + r * 1.45], fill="#6a4a2e", width=15)
    # ficha pautada
    d.rounded_rectangle([656, 78, 924, 492], 4, fill="#f7efda")
    for yy in range(128, 480, 28):
        d.line([668, yy, 912, yy], fill="#e3d5b4", width=1)
    d.text((676, 92), "Ficha de conservação", font=fonte(19, True, serif=True), fill="#5a3d22")
    linhas = ["danos: 7 · área 18,5%", "gravidade média 2,57", "",
              "recuperabilidade", "74,5/100", "",
              "1. isolamento (mofo)", "2. scan 600 dpi", "3. cópia de trabalho",
              "4. recuperação de tom", "5. manchas · riscos…", "tempo: ≈105 min"]
    for i, linha in enumerate(linhas):
        cor = "#7a4a1e" if linha == "74,5/100" else "#3a2a1a"
        tam = 34 if linha == "74,5/100" else 16
        d.text((676, 128 + i * 28), linha, font=fonte(tam, linha == "74,5/100", serif=True), fill=cor)
    # pincéis e frascos
    for i, px in enumerate([120, 170]):
        d.line([px, 512, px + 8, 578], fill="#c9a86a", width=9)
        d.polygon([(px - 5, 512), (px + 5, 512), (px, 488)], fill="#4a3421")
    for px, rotulo in [(260, "água"), (330, "álcool")]:
        d.rounded_rectangle([px, 518, px + 46, 580], 7, fill="#b8ccc2", outline="#e8f0ec")
        d.rectangle([px + 14, 504, px + 32, 518], fill="#3a2a1a")
        d.rectangle([px + 4, 536, px + 42, 556], fill="#f7efda")
        d.text((px + 23, 546), rotulo, font=fonte(11), fill="#5a3d22", anchor="mm")
    d.text((470, 540), "antes ⟷ depois: arraste o corte", font=fonte(17, serif=True), fill="#f2e3c2")
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    quadro(0.5).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = []
    cortes = [1.0, 0.85, 0.7, 0.55, 0.4, 0.25, 0.1, 0.0, 0.0, 0.25, 0.5, 0.5]
    for i, c in enumerate(cortes):
        quadros.append(quadro(c, 0.35 + 0.05 * i).resize((720, 450)))
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=260, loop=0)
    print("print.png e demo.gif gerados")


if __name__ == "__main__":
    main()
