"""Gera print.png e demo.gif do ARA 239 com PIL (vinho/preto/âmbar)."""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ASSETS = os.path.join(RAIZ, "assets")
os.makedirs(ASSETS, exist_ok=True)
W, H = 1200, 750
FUNDO, CARTAO, TEXTO, SUAVE, AMBAR, VERMELHO = (
    (20, 6, 10), (52, 16, 28), (255, 246, 232), (216, 169, 126),
    (255, 179, 71), (255, 59, 48))
GRADE = [
    ("06:00–08:00", "Bom Dia, Bairro", "Dona Cida", "encerrado"),
    ("08:00–09:00", "Jornal da Manhã", "Rafael Prado", "encerrado"),
    ("09:00–11:00", "Manhã de Música", "Lúcia Mendes", "no ar"),
    ("11:30–13:00", "Almoço com Viola", "Seu Zé", "a seguir"),
    ("13:00–15:00", "Tarde Jovem", "Bia Santos", "a seguir"),
    ("15:00–16:00", "Esporte Local", "Rafael Prado", "a seguir"),
    ("19:00–21:00", "Noite de Seresta", "Dona Cida", "a seguir"),
]


def fonte(tamanho, negrito=False):
    nome = "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"
    for base in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        caminho = base + nome
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def quadro(pulso):
    img = Image.new("RGB", (W, H), FUNDO)
    d = ImageDraw.Draw(img)
    d.ellipse([-220, -300, 420, 300], fill=(92, 16, 36))
    for i, rotulo in enumerate(["Estúdio", "Grade do dia", "Participação", "local · 2390"]):
        x = 48 + i * 196
        d.rounded_rectangle([x, 36, x + 180, 78], 21,
                            fill=AMBAR if i == 0 else CARTAO)
        d.text((x + 90, 57), rotulo, font=fonte(17, i == 0),
               fill=(42, 18, 0) if i == 0 else SUAVE, anchor="mm")
    d.text((48, 104), "Rádio Voz do Bairro FM 87,9", font=fonte(34, True), fill=TEXTO)
    d.rounded_rectangle([48, 162, 640, 560], 26, fill=CARTAO)
    brilho = 34 if pulso % 2 == 0 else 12
    d.rounded_rectangle([84 - brilho // 3, 196 - brilho // 3, 300 + brilho // 3, 268 + brilho // 3],
                        18, fill=(120, 20, 24))
    d.rounded_rectangle([84, 196, 300, 268], 16, fill=VERMELHO)
    d.text((192, 232), "● NO AR", font=fonte(30, True), fill=(255, 255, 255), anchor="mm")
    d.text((604, 196), "10:20", font=fonte(72, True), fill=AMBAR, anchor="ra")
    d.text((84, 300), "Manhã de Música", font=fonte(38, True), fill=TEXTO)
    d.text((84, 352), "com Lúcia Mendes · próximo: Almoço com Viola às 11:30",
           font=fonte(19), fill=SUAVE)
    for i, (valor, rotulo) in enumerate([("11.5 h", "de programação"),
                                         ("0", "conflitos"), ("2", "buracos na grade")]):
        x = 84 + i * 176
        d.rounded_rectangle([x, 404, x + 160, 478], 16, fill=(72, 24, 40))
        d.text((x + 16, 416), valor, font=fonte(30, True), fill=AMBAR)
        d.text((x + 16, 450), rotulo, font=fonte(15), fill=SUAVE)
    d.text((84, 500), "Recados moderados: 2 liberados · 2 segurados",
           font=fonte(18), fill=TEXTO)
    d.rounded_rectangle([676, 162, 1152, 560], 26, fill=CARTAO)
    d.text((712, 190), "GRADE DE PROGRAMAÇÃO", font=fonte(17, True), fill=AMBAR)
    for i, (hora, nome, locutor, estado) in enumerate(GRADE):
        y = 232 + i * 46
        if estado == "no ar":
            d.rounded_rectangle([700, y - 6, 1128, y + 36], 12, fill=(110, 30, 34))
        d.text((712, y), hora, font=fonte(16), fill=SUAVE)
        d.text((852, y), nome, font=fonte(18, estado == "no ar"), fill=TEXTO)
        d.text((1128, y), estado, font=fonte(15, estado == "no ar"),
               fill=VERMELHO if estado == "no ar" else SUAVE, anchor="ra")
    d.text((48, 606), "ARA 239 · Rádio Comunitária — programação, locução e participação local",
           font=fonte(21, True), fill=TEXTO)
    d.text((48, 644), "conflitos e buracos detectados · recado só vai ao ar com moderação",
           font=fonte(18), fill=SUAVE)
    return img


def main():
    quadro(0).save(os.path.join(ASSETS, "print.png"))
    quadros = [quadro(i) for i in range(8)]
    quadros[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=450, loop=0)
    print("assets gerados: print.png, demo.gif")


if __name__ == "__main__":
    main()
