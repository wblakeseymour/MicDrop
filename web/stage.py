# SPDX-License-Identifier: MPL-2.0
"""Stage only the MicDrop changes in a new folder. Run against a local static export."""
from argparse import ArgumentParser
from hashlib import sha256
from pathlib import Path
from xml.etree import ElementTree
import re

SITE = "https://maskarauder.com"
EN = "/guides/share-pc-audio-with-two-phones/"
AR = "/es-ar/guias/escuchar-audio-pc-en-dos-celulares/"
NEW = Path(__file__).resolve().parent / "public"
META = (
    "Stream PC audio over Wi-Fi to up to four phones. Get the free MicDrop desktop app "
    "and paid iPhone or Android app. Mic return needs a virtual audio cable."
)
HERO = (
    "Listen to one Windows 11 PC on up to four phones. Everyone uses their own "
    "headphones and controls their volume. Linux and Apple Silicon Mac hosts are experimental."
    '<br class="desktop-break"> The desktop app is free. The App Store and Google Play apps '
    "are one-time purchases. Sending your microphone back requires a separate virtual audio cable."
)
LINKS = (
    f'<a href="{EN}">Share one PC with two pairs of headphones</a> · '
    f'<a href="{AR}" lang="es-AR" hreflang="es-AR">Escuchá tu compu en dos celus '
    '(Argentina)</a>'
)
# Check only the text being replaced, so independent changes elsewhere survive.
OLD_META = "9e1d2f3764ee4cb94270f0b7bc724814fd1734e1ddbe9204f31d3581efbf4dc0"
OLD_HERO = "8237d421976f78b524298f2eb201386b9f8c932e95d2e978bdfd4a047fd2a4da"


def before(page, anchor, block):
    if page.count(anchor) != 1:
        raise ValueError(f"Expected a single {anchor} in the export")
    return page.replace(anchor, block + "\n" + anchor)


def replace_text(page, start, end, expected, updated):
    if page.count(start) != 1:
        raise ValueError(f"Check updated markup near {start}")
    left, _, body = page.partition(start)
    old, found, right = body.partition(end)
    if not found or sha256(old.encode()).hexdigest() != expected:
        raise ValueError(f"New text near {start}. Compare it by hand to avoid losing edits.")
    return left + start + updated + end + right


def product(page):
    for key in ('name="description"', 'property="og:description"', 'name="twitter:description"'):
        page = replace_text(page, f'<meta {key} content="', '"', OLD_META, META)
    page = replace_text(
        page, '<p class="hero-description" itemprop="description">', '</p>', OLD_HERO, HERO
    )
    return before(page, '<div class="hero-actions">', f'<p class="hero-footnote">{LINKS}</p>')


def stage(source, dest):
    if not source.is_dir() or dest.exists() or dest.is_symlink() or dest.is_relative_to(source):
        raise ValueError("Choose an existing input tree and a new sibling output folder")
    changes = {}
    for path in NEW.rglob("*"):
        if not path.is_file():
            continue
        name = path.relative_to(NEW).as_posix()
        target = source / name
        if target.exists() or target.is_symlink():
            raise ValueError(f"{name} already exists in the site")
        changes[name] = path.read_bytes()
    for name in (
        "micdrop/index.html", "guides/index.html", "guides/stream-pc-audio-to-android/index.html",
        "guides/stream-pc-audio-to-iphone/index.html", "sitemap.xml",
    ):
        raw = (source / name).read_bytes()
        page = raw.decode()
        if AR in page or EN in page:
            raise ValueError(f"Check existing links in {name}")
        if name == "micdrop/index.html":
            updated = product(page)
        elif name == "guides/index.html":
            updated = before(
                page, '<section class="container guide-hub-product"',
                f'<section class="container prose"><h2>Listening together</h2><p>{LINKS}</p></section>',
            )
        elif name == "sitemap.xml":
            urls = [node.text for node in ElementTree.fromstring(page).findall(".//{*}loc")]
            if len(urls) < 2 or SITE + "/micdrop/" not in urls:
                raise ValueError("Expected the existing site sitemap")
            rows = [f"  <url><loc>{SITE}{slug}</loc></url>" for slug in (EN, AR)]
            updated = before(page, "</urlset>", "\n".join(rows))
            ElementTree.fromstring(updated)
        else:
            updated = before(
                page, '<aside class="micdrop-cta" aria-labelledby="cta-title">',
                f'<p class="prose">Another listener? {LINKS}</p>',
            )
        if b"\r\n" in raw:
            updated = re.sub(r"(?<!\r)\n", "\r\n", updated)
        changes[name] = updated.encode()
    dest.mkdir(parents=True)
    for name, data in changes.items():
        target = dest / name
        target.parent.mkdir(exist_ok=True, parents=True)
        target.write_bytes(data)
        print(name)


if __name__ == "__main__":
    parser = ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("dest", type=Path)
    args = parser.parse_args()
    stage(args.source.resolve(), args.dest.resolve())
