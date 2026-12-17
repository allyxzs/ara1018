#!/usr/bin/env python3
"""Generate print.png and demo.gif reflecting the dark red/amber UI (PIL only)."""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(__file__), "..")
ASSETS = os.path.join(ROOT, "assets")
W, H = 1200, 760
BG = (18, 11, 13)
CARD = (38, 24, 28)
RED, AMBER, GREEN = (255, 59, 48), (255, 176, 32), (46, 230, 107)
INK, MUTED = (255, 244, 236), (255, 181, 157)
HAZARDS = [("Heat wave", 70.1, RED), ("Flooding", 62.3, AMBER),
           ("Windstorm", 42.2, AMBER), ("Drought", 40.4, AMBER)]


def font(size, bold=False):
    names = ["DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"]
    for base in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        for name in names:
            p = base + name
            if os.path.exists(p):
                return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def frame(t=1.0):
    img = Image.new("RGB", (W, H), BG)
    d = ImageDraw.Draw(img, "RGBA")
    for i in range(0,260,4):  # red glow top-right, amber glow left
        d.ellipse([W - 420 + i, -300 + i, W + 260 - i, 340 - i], fill=(255, 59, 48, 2))
        d.ellipse([-320 + i, 180 + i, 320 - i, 700 - i], fill=(255, 176, 32, 2))
    d.rounded_rectangle([48, 40, 116, 108], 18, fill=RED)
    d.text((56, 62), "1018", font=font(19, True), fill=(26, 13, 8))
    d.text((136, 44), "ARA 1018 · Urban Climate Guardian", font=font(36, True), fill=INK)
    d.text((138, 90), "Civil-defense risk matrix — heat · flood · wind · drought",
           font=font(20), fill=MUTED)
    for j, lab in enumerate(["EN", "PT", "ES"]):
        x = 980 + j * 62
        d.rounded_rectangle([x, 48, x + 54, 88], 20, fill=AMBER if j == 0 else CARD)
        d.text((x + 13, 58), lab, font=font(18, True), fill=(26, 13, 8) if j == 0 else INK)
    # overall card
    d.rounded_rectangle([48, 140, 400, 360], 24, fill=CARD, outline=(255, 255, 255, 40))
    d.text((76, 162), "OVERALL RISK", font=font(17, True), fill=AMBER)
    overall = 63.6 * min(1.0, t * 1.4)
    d.text((74, 190), f"{overall:.1f}", font=font(92, True), fill=INK)
    d.rounded_rectangle([76, 300, 210, 340], 20, fill=(255, 176, 32, 60))
    d.text((96, 308), "AMBER", font=font(20, True), fill=AMBER)
    # checklist card
    d.rounded_rectangle([424, 140, 1152, 360], 24, fill=CARD, outline=(255, 255, 255, 40))
    d.text((452, 162), "Prevention checklist (priority order)", font=font(24, True), fill=INK)
    items = ["1. [heat] Open cooling points, check on vulnerable neighbours",
             "2. [heat] Suspend outdoor exertion at peak heat",
             "3. [flood] Inspect drains; waterproof grab bag ready",
             "4. [drought] Reduce non-essential water use"]
    shown = max(1, int(math.ceil(t * len(items))))
    for i, item in enumerate(items[:shown]):
        d.text((452, 212 + i * 36), item, font=font(20), fill=INK)
    # risk matrix
    for i, (name, score, color) in enumerate(HAZARDS):
        x = 48 + i * 282
        d.rounded_rectangle([x, 392, x + 262, 660], 24, fill=CARD, outline=(255, 255, 255, 40))
        for j, c in enumerate([GREEN, AMBER, RED]):
            on = (score >= 65 and j == 2) or (35 <= score < 65 and j == 1) or (score < 35 and j == 0)
            cx = x + 36 + j * 36
            d.ellipse([cx, 420, cx + 24, 444], fill=c if on else (58, 39, 44))
        d.text((x + 28, 462), name, font=font(24, True), fill=INK)
        d.text((x + 28, 498), f"{score * min(1.0, t * 1.3):.1f}", font=font(58, True), fill=color)
        d.rounded_rectangle([x + 28, 596, x + 234, 616], 10, fill=(43, 26, 30))
        w = int(206 * score / 100 * min(1.0, t * 1.3))
        if w > 4:
            d.rounded_rectangle([x + 28, 596, x + 28 + w, 616], 10, fill=color)
    d.text((48, 700), "Local prevention estimate — not an official alert. In an emergency contact civil defense / firefighters.",
           font=font(18), fill=MUTED)
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    frame(1.0).save(os.path.join(ASSETS, "print.png"))
    frames = [frame(t / 11) for t in range(12)] + [frame(1.0)] * 6
    frames[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("print.png + demo.gif written")


if __name__ == "__main__":
    main()
