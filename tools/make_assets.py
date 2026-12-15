#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 636.

Cena: telefone de disco preto de baquelite à esquerda, bloco de
recados com a transcrição no meio e fichário rotativo de contatos à
direita. O GIF gira o disco e faz as fichas do registro aparecerem
uma a uma no fichário.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
LARG, ALT = 820, 460

FUNDO = (36, 26, 18)
BAQUELITE = (22, 22, 25)
BAQUELITE_CLARO = (52, 52, 58)
CREME = (232, 220, 192)
PAPEL = (239, 227, 194)
TINTA = (51, 39, 15)
LATAO = (201, 162, 39)
VERMELHO = (122, 46, 34)
VERDE = (62, 107, 58)
CINZA = (184, 168, 136)


def fonte(tamanho, negrito=False, serif=True):
    if serif:
        candidatos = [
            "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
            else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
        ]
    else:
        candidatos = [
            "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf" if negrito
            else "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
        ]
    for caminho in candidatos:
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def desenhar_telefone(d, giro_graus):
    cx, cy = 150, 268
    # monofone
    d.rounded_rectangle([cx - 118, 96, cx + 118, 150], 26, fill=BAQUELITE, outline=BAQUELITE_CLARO, width=2)
    for lado in (-1, 1):
        ex = cx + lado * 88
        d.ellipse([ex - 34, 104, ex + 34, 164], fill=(14, 14, 16), outline=BAQUELITE_CLARO, width=2)
        d.ellipse([ex - 16, 120, ex + 16, 148], fill=(38, 38, 44))
    # base
    d.rounded_rectangle([cx - 126, 150, cx + 126, 404], 24, fill=BAQUELITE, outline=BAQUELITE_CLARO, width=2)
    # disco giratório
    r = 92
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(16, 16, 18), outline=(92, 92, 100), width=3)
    for i, digito in enumerate("1234567890"):
        ang = math.radians(-210 + i * 28 + giro_graus)
        fx, fy = cx + 66 * math.cos(ang), cy + 66 * math.sin(ang)
        d.ellipse([fx - 17, fy - 17, fx + 17, fy + 17], fill=(5, 5, 6), outline=(110, 110, 118), width=2)
        d.text((fx, fy), digito, font=fonte(15, True), fill=CREME, anchor="mm")
    d.ellipse([cx - 34, cy - 34, cx + 34, cy + 34], fill=CREME, outline=LATAO, width=3)
    d.text((cx, cy - 10), "PONTE", font=fonte(11, True), fill=TINTA, anchor="mm")
    d.text((cx, cy + 4), "DE VOZ", font=fonte(11, True), fill=TINTA, anchor="mm")
    d.text((cx, cy + 18), "636", font=fonte(12, True), fill=VERMELHO, anchor="mm")
    # batente de latão
    bx, by = cx + 96, cy + 62
    d.line([bx, by, bx + 16, by + 44], fill=LATAO, width=9)
    d.text((cx, 386), "BAQUELITE · 6360", font=fonte(12, True), fill=LATAO, anchor="mm")


def desenhar_bloco(d):
    x0, y0, x1, y1 = 310, 108, 540, 404
    d.rounded_rectangle([x0, y0, x1, y1], 4, fill=PAPEL)
    for y in range(y0 + 34, y1 - 8, 24):
        d.line([x0 + 10, y, x1 - 10, y], fill=(205, 184, 140), width=1)
    d.text((x0 + 16, y0 + 12), "Bloco de recados", font=fonte(16, True), fill=TINTA)
    linhas = [
        "Contato: Marina Duarte",
        "Consentimento: sim",
        "[00:08] Marina: a proposta",
        "  ficou ótima…",
        "[01:15] Você: vou enviar o",
        "  contrato amanhã…",
        "[02:00] Marina: por favor,",
        "  me manda o boleto…",
        "[02:30] Você: visita dia 22,",
        "  te ligo em 2 dias…",
    ]
    for i, linha in enumerate(linhas):
        d.text((x0 + 16, y0 + 44 + i * 24), linha, font=fonte(12, serif=False), fill=TINTA)


FICHAS = [
    ("Marina Duarte", VERMELHO, ["Padaria Trigo Real", "sentimento positivo (+4)", "tel. ••••4321"]),
    ("Compromissos", VERDE, ["Você: contrato até", "  2026-12-16", "Você: visita dia 22"]),
    ("Follow-up", VERMELHO, ["2026-12-16 — prazo do", "contrato revisado", "ação: enviar boleto"]),
]


def desenhar_fichario(d, fichas_visiveis):
    x0 = 572
    d.text((x0 + 104, 92), "Fichário rotativo", font=fonte(16, True), fill=CREME, anchor="mm")
    d.line([x0 + 20, 108, x0 + 188, 108], fill=LATAO, width=3)
    d.ellipse([x0 + 96, 100, x0 + 112, 116], fill=LATAO)
    for i in range(min(fichas_visiveis, len(FICHAS))):
        titulo, cor, linhas = FICHAS[i]
        y0 = 126 + i * 96
        d.rounded_rectangle([x0, y0, x0 + 208, y0 + 84], 6, fill=(244, 236, 212))
        d.rectangle([x0, y0, x0 + 208, y0 + 12], fill=cor)
        d.text((x0 + 14, y0 + 20), titulo, font=fonte(15, True), fill=TINTA)
        for j, linha in enumerate(linhas):
            d.text((x0 + 14, y0 + 42 + j * 15), linha, font=fonte(11, serif=False), fill=TINTA)


def cena(giro, fichas):
    img = Image.new("RGB", (LARG, ALT), FUNDO)
    d = ImageDraw.Draw(img)
    d.rectangle([0, ALT - 46, LARG, ALT], fill=(26, 18, 11))
    d.text((410, 38), "ARA 636 · Ponte de Voz", font=fonte(27, True), fill=CREME, anchor="mm")
    d.text((410, 66), "o disco gira, a ficha entra no fichário", font=fonte(14), fill=CINZA, anchor="mm")
    desenhar_telefone(d, giro)
    desenhar_bloco(d)
    desenhar_fichario(d, fichas)
    d.text((410, ALT - 24), "transcrição local → registro de CRM · 127.0.0.1:6360",
           font=fonte(13), fill=CINZA, anchor="mm")
    return img


def main():
    assets = os.path.join(RAIZ, "assets")
    os.makedirs(assets, exist_ok=True)
    cena(0, 3).save(os.path.join(assets, "print.png"))
    quadros = []
    for passo in range(14):
        giro = min(passo, 8) * 34
        fichas = 0 if passo < 6 else min(3, passo - 5)
        quadros.append(cena(giro, fichas))
    quadros[0].save(
        os.path.join(assets, "demo.gif"), save_all=True,
        append_images=quadros[1:], duration=260, loop=0,
    )
    print("print.png e demo.gif gerados em", assets)


if __name__ == "__main__":
    main()
