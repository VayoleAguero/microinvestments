# Запуск из mobile/ (E3):
#   docker run --rm -v "$PWD/android/app/src/main/res:/res" -v "$PWD/tool:/s" python:3.12.8-slim \
#     sh -c "pip install -q pillow==11.0.0 && python -I /s/generate_launcher_icons.py /res"
# Растровые иконки для Android < 8 из тех же форм, что и ic_launcher_foreground.xml.
import sys
from PIL import Image, ImageDraw

GREEN = (4, 120, 87, 255)
WHITE = (255, 255, 255, 255)
out = sys.argv[1]
for name, px in [("mdpi", 48), ("hdpi", 72), ("xhdpi", 96), ("xxhdpi", 144), ("xxxhdpi", 192)]:
    S = 4  # суперсэмплинг для сглаживания
    size = px * S
    img = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    d.ellipse([0, 0, size - 1, size - 1], fill=GREEN)
    # Координаты в системе 108×108 с обрезкой до центральных 72 (как у legacy-иконок).
    k = size / 72.0
    def p(x, y):
        return ((x - 18) * k, (y - 18) * k)
    for x, top in [(34, 62), (48, 54), (62, 44)]:
        d.rounded_rectangle([p(x, top), p(x + 12, 76)], radius=2 * k, fill=WHITE)
    w = int(4 * k)
    d.line([p(36, 54), p(50, 42), p(58, 47), p(72, 34)], fill=WHITE, width=w, joint="curve")
    d.line([p(64, 34), p(72, 34), p(72, 42)], fill=WHITE, width=w, joint="curve")
    for pt in [p(36, 54), p(72, 34), p(64, 34), p(72, 42)]:
        d.ellipse([pt[0] - w / 2, pt[1] - w / 2, pt[0] + w / 2, pt[1] + w / 2], fill=WHITE)
    img.resize((px, px), Image.LANCZOS).save(f"{out}/mipmap-{name}/ic_launcher.png")
    print(name, px)
