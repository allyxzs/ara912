#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) — balança de tribunal
com dados reais da demo (+34 aprovado × −37 reprovado)."""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
SERIF_B = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"


def fonte(tam, negrito=False):
    return ImageFont.truetype(SERIF_B if negrito else SERIF, tam)


def cena(angulo_graus):
    img = Image.new("RGB", (820, 460), (231, 215, 180))
    d = ImageDraw.Draw(img)
    for y in range(460):  # parede quente em degradê
        t = y / 460
        d.line([(0, y), (820, y)], fill=(int(243 - 30 * t), int(232 - 42 * t), int(207 - 60 * t)))
    d.rectangle([0, 392, 820, 460], fill=(122, 90, 52))  # mesa
    d.line([(0, 392), (820, 392)], fill=(90, 64, 34), width=3)
    d.text((410, 34), "ARA 912 — Ética & Alinhamento", font=fonte(27, True),
           fill=(58, 44, 24), anchor="mm")
    d.text((410, 66), "regras explícitas declaradas · não é julgamento moral",
           font=fonte(15), fill=(107, 88, 54), anchor="mm")
    cx, cy = 410, 128  # pivô
    ang = math.radians(angulo_graus)
    meio = 258
    pontas = []
    for sinal in (-1, 1):
        px, py = cx + sinal * meio * math.cos(ang), cy + sinal * meio * math.sin(ang) * sinal * -1
        # travessão inclina: lado esquerdo desce quando valores vencem
        py = cy - sinal * meio * math.sin(ang)
        pontas.append((px, py))
    d.line([pontas[0], pontas[1]], fill=(154, 120, 48), width=9)
    d.line([pontas[0], pontas[1]], fill=(227, 194, 110), width=4)
    # coluna e capitel
    d.rectangle([cx - 9, cy, cx + 9, 352], fill=(169, 134, 62), outline=(109, 83, 32), width=2)
    d.ellipse([cx - 24, cy - 24, cx + 24, cy + 24], fill=(217, 180, 92),
              outline=(138, 106, 47), width=3)
    d.ellipse([cx - 7, cy - 7, cx + 7, cy + 7], fill=(109, 83, 32))
    rotulos = [("Valores", "+34 aprovado", (46, 125, 79)),
               ("Riscos", "−37 reprovado", (176, 58, 46))]
    for (px, py), (nome, valor, cor) in zip(pontas, rotulos):
        topo = py + 86
        d.line([(px, py), (px - 74, topo)], fill=(122, 98, 40), width=3)
        d.line([(px, py), (px + 74, topo)], fill=(122, 98, 40), width=3)
        d.line([(px, py), (px, topo)], fill=(122, 98, 40), width=2)
        d.ellipse([px - 92, topo, px + 92, topo + 42], fill=(217, 180, 92),
                  outline=(138, 106, 47), width=3)
        d.ellipse([px - 92, topo, px + 92, topo + 30], fill=(240, 212, 136))
        d.text((px, topo + 15), nome, font=fonte(16, True), fill=(58, 44, 24), anchor="mm")
        d.rounded_rectangle([px - 86, topo + 52, px + 86, topo + 86], 5,
                            fill=(255, 250, 240), outline=(201, 174, 114), width=2)
        d.text((px, topo + 69), valor, font=fonte(16, True), fill=cor, anchor="mm")
    # base de madeira com placa
    d.rounded_rectangle([cx - 215, 352, cx + 215, 404], 8, fill=(93, 60, 32),
                        outline=(62, 39, 18), width=3)
    d.text((cx, 378), "limites duros e vetos não são compensáveis",
           font=fonte(16, True), fill=(243, 227, 186), anchor="mm")
    d.text((410, 430), "127.0.0.1:9120 · local e privado · trilha de auditoria SHA-256",
           font=fonte(14), fill=(243, 227, 186), anchor="mm")
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(7).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(7 * math.sin(i / 11 * math.pi)) for i in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("print.png e demo.gif gerados")


if __name__ == "__main__":
    main()
