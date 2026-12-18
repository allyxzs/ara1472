#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: dark ruled light-curve notebook, spiral holes,
red margin, amber (#fde68a) curve with brighter-up magnitude axis.
"""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = (253, 230, 138)


def font(size, bold=False):
    name = "DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"
    path = "/usr/share/fonts/truetype/dejavu/" + name
    if os.path.exists(path):
        return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (16, 12, 6))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(16 + int(10 * y / H), 12 + int(7 * y / H), 6 + int(3 * y / H)))
    d.ellipse([-200, -240, 430, 300], fill=ACCENT + (42,))
    d.ellipse([830, 430, 1370, 920], fill=(180, 83, 9, 55))
    # header pills
    d.rounded_rectangle([48, 34, 585, 90], 28, fill=(255, 251, 235, 16), outline=ACCENT + (90,))
    d.text((74, 48), "ARA 1472 · Variable Star Observer", font=font(24, True), fill=(254, 243, 199))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 34, x + 60, 90], 28, fill=ACCENT if i == 0 else (255, 251, 235, 20))
        d.text((x + 16, 50), lab, font=font(20, True), fill=(69, 26, 3) if i == 0 else (253, 230, 138))
    d.text((52, 112), "Light-curve notebook · phase fold · period search", font=font(29, True), fill=(255, 247, 221))
    # notebook panel
    d.rounded_rectangle([48, 172, 1152, 560], 26, fill=(23, 17, 6, 235), outline=ACCENT + (110,), width=2)
    for y in range(202, 560, 30):  # ruled lines
        d.line([(48, y), (1152, y)], fill=ACCENT + (34,))
    d.line([(132, 172), (132, 560)], fill=(248, 113, 113, 140), width=3)  # margin
    for i in range(6):  # spiral holes
        y = 205 + i * 62
        d.ellipse([72, y, 98, y + 26], fill=(10, 7, 3), outline=ACCENT + (130,), width=3)
    d.text((156, 192), "Demo Cepheid D-1472 (fictional)", font=font(24, True), fill=(255, 247, 221))
    # curve (brighter up), revealed progressively with t
    x0, x1, ymid, amp = 170, 1100, 380, 105
    pts = []
    for i in range(97):
        x = x0 + (x1 - x0) * i / 96
        y = ymid - amp * math.sin(2 * math.pi * (i / 96) * 4.14 + 0.4)
        pts.append((x, y))
    n = max(2, int(len(pts) * (0.25 + 0.75 * t)))
    d.line([(x0, ymid), (x1, ymid)], fill=(245, 158, 11, 150), width=2)
    d.line(pts[:n], fill=ACCENT, width=5, joint="curve")
    for i in range(0, n, 4):
        x, y = pts[i]
        d.ellipse([x - 6, y - 6, x + 6, y + 6], fill=(255, 247, 221), outline=(180, 83, 9), width=2)
    d.text((170, 516), "JD 2461000.5", font=font(19), fill=ACCENT)
    d.text((952, 516), "JD 2461017.9", font=font(19), fill=ACCENT)
    # KPI cards
    cards = [("AMPLITUDE", "0.954 mag"), ("MEAN MAGNITUDE", "8.410"), ("PERIOD (EST.)", "4.190 d"), ("OBSERVATIONS", "48")]
    for i, (lab, val) in enumerate(cards):
        x = 48 + i * 282
        d.rounded_rectangle([x, 588, x + 258, 700], 24, fill=(255, 251, 235, 16), outline=ACCENT + (70,))
        d.text((x + 22, 606), lab, font=font(17, True), fill=ACCENT)
        d.text((x + 22, 636), val, font=font(36, True), fill=(255, 247, 221))
    return img


def main():
    assets = os.path.join(ROOT, "assets")
    os.makedirs(assets, exist_ok=True)
    frame(1.0).save(os.path.join(assets, "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(assets, "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("wrote assets/print.png assets/demo.gif")


if __name__ == "__main__":
    main()
