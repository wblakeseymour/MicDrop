# SPDX-License-Identifier: MPL-2.0
"""Stage only the MicDrop changes in a new folder. Run against a local static export."""
from argparse import ArgumentParser
from hashlib import sha256
from pathlib import Path
from urllib.parse import urljoin
from xml.etree import ElementTree
import re

SITE = "https://maskarauder.com"
SHARE = "/guides/share-pc-audio-multiple-phones/"
AR_SHARE = "/es-ar/guias/escuchar-audio-pc-en-dos-celulares/"
AWAY = "/guides/hear-pc-audio-away-from-your-desk/"
AR_AWAY = "/es-ar/guias/escuchar-la-compu-desde-otra-habitacion/"
NEW_ROUTES = (AR_SHARE, AWAY, AR_AWAY)
NEW = Path(__file__).resolve().parent / "public"
SITEMAP = "sitemap.xml"
GUIDES = "guides/index.html"
PRODUCT = "micdrop/index.html"
MULTI = SHARE.strip("/") + "/index.html"
PHONE_GUIDES = (
    "guides/stream-pc-audio-to-android/index.html",
    "guides/stream-pc-audio-to-iphone/index.html",
)
# The site repeats the number of English guides on six pages, including metadata.
# Keep the existing 35. Add one searchable guide with a regional alternative.
COUNTS = {
    "index.html": 5,
    "streaming/index.html": 4,
    "subathon-timer/index.html": 1,
    "tools/index.html": 1,
    GUIDES: 1,
    PRODUCT: 1,
}
COUNT_PATTERN = re.compile(
    r"\b35(?= (?:guides?\b|audio (?:&amp;|and) streaming guides|practical guides))", re.I
)
META = (
    "Listen to PC audio on up to four phones over Wi-Fi. MicDrop for Windows is free. "
    "The iPhone and Android apps are one-time store purchases."
)
HERO = (
    "Hear Windows 11 audio on up to four phones. Each listener controls their own volume. "
    "Linux and Apple Silicon Mac hosts are experimental."
    '<br class="desktop-break"> The desktop app is free. The App Store and Google Play apps '
    "are one-time purchases. Using your phone as a mic in Discord or OBS needs a virtual audio cable."
)
LINKS = (
    f'<a href="{AWAY}">Hear your PC from another room</a> · '
    f'<a href="{AR_AWAY}" lang="es-AR" hreflang="es-AR">Escuchá la compu desde otra habitación</a>'
)
LANGUAGE = f'<a href="{AR_SHARE}" lang="es-AR" hreflang="es-AR">Español (Argentina)</a>'
CARD = (
    f'<a class="guide-card" href="{AWAY}" data-guide-card data-category="Get connected" '
    'data-search="Hear PC audio on your phone away from your desk Windows 11 MicDrop iPhone '
    'Android lock screen tutorial export alert another room remote desktop cellular Wi-Fi '
    'escuchar audio compu celular otra habitación Argentina">'
    '<span class="eyebrow">Get connected</span><h3>Hear PC audio away from your desk</h3>'
    '<p>Follow a tutorial or hear an export finish in another room. Test the sound with your '
    'phone locked and check what changes outside your home network.</p>'
    '<span class="card-link">Read the guide <span aria-hidden="true">→</span></span></a>'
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


def update_count(page, name):
    changed, count = COUNT_PATTERN.subn("36", page)
    if count != COUNTS[name]:
        raise ValueError(f"Check current guide count in {name}")
    return changed


def add_card(page):
    anchor = f'<a class="guide-card" href="{SHARE}" data-guide-card '
    if page.count(" data-guide-card ") != 35:
        raise ValueError("Check search directory before adding a new guide")
    return before(page, anchor, CARD)


def localize_sharing(page):
    canonical = f'<link rel="canonical" href="{SITE}{SHARE}">'
    if re.search(r"""hreflang\s*=|rel\s*=\s*["']alternate["']""", page, re.I):
        raise ValueError("Compare existing language links in the sharing guide")
    annotations = "\n".join(
        f'<link rel="alternate" hreflang="{lang}" href="{SITE}{path}">'
        for lang, path in (("en", SHARE), ("es-AR", AR_SHARE), ("x-default", SHARE))
    )
    page = before(page, canonical, annotations)
    return before(page, '<h1 itemprop="headline">', f'<p class="article-meta">{LANGUAGE}</p>')


def update_sitemap(page):
    urls = [node.text for node in ElementTree.fromstring(page).findall(".//{*}loc")]
    if not {SITE + "/micdrop/", SITE + SHARE}.issubset(urls):
        raise ValueError("Expected the current site with the published sharing guide")
    rows = [f"  <url><loc>{SITE}{slug}</loc></url>" for slug in NEW_ROUTES]
    updated = before(page, "</urlset>", "\n".join(rows))
    ElementTree.fromstring(updated)
    return updated


def update_page(name, page):
    if any(slug.rstrip("/") in page for slug in NEW_ROUTES):
        raise ValueError(f"Check existing links in {name}")
    if name == PRODUCT:
        return update_count(product(page), name)
    if name in COUNTS:
        page = update_count(page, name)
    if name == GUIDES:
        return add_card(page)
    if name == MULTI:
        return localize_sharing(page)
    if name == SITEMAP:
        return update_sitemap(page)
    if name in PHONE_GUIDES:
        return before(
            page, '<aside class="micdrop-cta" aria-labelledby="cta-title">',
            f'<p class="prose">{LINKS}</p>',
        )
    return page


def for_web(path, name):
    """Use clean paths in production and ordinary local file links in the preview."""
    data = path.read_bytes()
    if not name.endswith("/index.html"):
        return data

    def clean(match):
        slug = urljoin("/" + name, match[1]).removesuffix("index.html")
        if slug not in NEW_ROUTES:
            raise ValueError(f"Unexpected local link in {name}")
        return f'href="{slug}"'

    return re.sub(r'href="(\.\./[^"]+/index\.html)"', clean, data.decode()).encode()


def stage(source, dest):
    source = source.resolve()
    if (dest.exists() or dest.is_symlink() or not source.is_dir()
            or dest.resolve().is_relative_to(source)):
        raise ValueError("Choose an existing input tree and a new sibling output folder")
    changes = {}
    for slug in NEW_ROUTES:
        if not (NEW / slug.strip("/") / "index.html").is_file():
            raise ValueError(f"Missing guide in package for {slug}")
        route = source / slug.strip("/")
        if route.exists() or route.is_symlink() or route.with_suffix(".html").exists():
            raise ValueError(f"{slug} already exists in the site")
    pages = [slug.strip("/") + "/index.html" for slug in NEW_ROUTES]
    assets = ["assets/micdrop-share/" + asset for asset in ("android.png", "iphone.png", "guide.css")]
    for name in (*pages, *assets):
        target = source / name
        if target.exists() or target.is_symlink():
            raise ValueError(f"{name} already exists in the site")
        changes[name] = for_web(NEW / name, name)
    existing = (PRODUCT, GUIDES, MULTI, *PHONE_GUIDES, SITEMAP)
    for name in (*existing, *sorted(COUNTS.keys() - {PRODUCT, GUIDES})):
        raw = (source / name).read_bytes()
        updated = update_page(name, raw.decode())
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
    stage(args.source, args.dest)
