#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Mirrors the real UI: dark amber premium dashboard, modern Snellen chart
with shrinking letter rows as the hero, same-day urgency banner, topic
cards and the 20-20-20 KPI.
"""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
AMBER = (245, 179, 1)
ORANGE = (255, 138, 0)
CREAM = (255, 243, 214)
MUTED = (230, 201, 138)


def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    if os.path.exists(p):
        return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (18, 11, 2))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(18 + int(16 * y / H), 11 + int(9 * y / H), 2 + int(3 * y / H)))
    d.ellipse([-200, -240, 440, 320], fill=AMBER + (52,))
    d.ellipse([840, 430, 1380, 920], fill=ORANGE + (40,))
    # top bar
    d.rounded_rectangle([48, 36, 560, 92], 28, fill=(255, 190, 60, 22), outline=(255, 190, 60, 80))
    d.text((72, 50), "ARA 1136 · Vision Guide", font=font(26, True), fill=CREAM)
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=AMBER if i == 0 else (255, 190, 60, 28))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(42, 26, 0) if i == 0 else CREAM)
    d.text((52, 116), "Modern Snellen chart · symptom urgency", font=font(30, True), fill=CREAM)
    # Snellen hero panel
    d.rounded_rectangle([48, 172, 620, 700], 32, fill=(255, 190, 60, 16), outline=(255, 190, 60, 70), width=2)
    rows = [("E", 92), ("F  P", 66), ("T  O  Z", 50), ("L  P  E  D", 38), ("P  E  C  F  D", 29), ("E  D  F  C  Z  P", 21)]
    sel = int(t * len(rows)) % len(rows)
    y = 196
    for i, (letters, size) in enumerate(rows):
        f = font(size, True)
        w = d.textlength(letters, font=f)
        if i == sel:
            d.rounded_rectangle([334 - w / 2 - 26, y - 6, 334 + w / 2 + 26, y + size + 16], 16,
                                fill=AMBER + (90,), outline=AMBER + (220,), width=2)
        d.text((334 - w / 2, y), letters, font=f, fill=(255, 255, 255) if i == sel else (255, 233, 184))
        y += size + 22
    d.text((76, 652), "Illustration only — not a vision test", font=font(19), fill=MUTED)
    # urgency banner + cards
    pulse = int(18 * (0.5 + 0.5 * t))
    d.rounded_rectangle([652, 172, 1152, 320], 28, fill=(251, 146, 60, 60 + pulse), outline=(251, 146, 60, 255), width=3)
    d.text((682, 194), "URGENT — SAME DAY", font=font(36, True), fill=(255, 255, 255))
    d.text((684, 246), "New flashes / floaters + recent blur", font=font(22), fill=CREAM)
    d.text((684, 280), "Contact eye care today.", font=font(22, True), fill=(255, 214, 140))
    cards = [("20-20-20", "screen break rule"), ("10 · 4", "symptoms · urgency levels"),
             ("Myopia · Dry eye", "plain-language topics")]
    for i, (val, lab) in enumerate(cards):
        yy = 344 + i * 122
        d.rounded_rectangle([652, yy, 1152, yy + 104], 26, fill=(255, 190, 60, 18), outline=(255, 190, 60, 60))
        d.text((682, yy + 16), val, font=font(36, True), fill=(255, 201, 77))
        d.text((684, yy + 64), lab, font=font(20), fill=MUTED)
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.68).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=150, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
