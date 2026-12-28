# SPDX-License-Identifier: MPL-2.0
from html.parser import HTMLParser
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest

from stage import (
    AR_AWAY, AR_SHARE, AWAY, GUIDES, MULTI, NEW, NEW_ROUTES, SHARE, SITE,
    SITEMAP, for_web, stage, update_page,
)


class Page(HTMLParser):
    def __init__(self, path):
        super().__init__()
        self.tags = []
        self.feed(path.read_text(encoding="utf-8"))

    def handle_starttag(self, tag, attrs):
        self.tags.append((tag, dict(attrs)))

    def all(self, tag):
        return [a for name, a in self.tags if name == tag]


class Pages(unittest.TestCase):
    def test_locales(self):
        for slug, language, en, ar in [
            (AR_SHARE, "es-AR", SHARE, AR_SHARE),
            (AR_AWAY, "es-AR", AWAY, AR_AWAY),
            (AWAY, "en", AWAY, AR_AWAY),
        ]:
            with self.subTest(slug=slug):
                source = NEW / slug.strip("/") / "index.html"
                page = Page(source)
                self.assertEqual(page.all("html"), [{"lang": language}])
                self.assertEqual(len(page.all("h1")), 1)
                self.assertEqual(len(page.all("details")), 4)
                self.assertEqual(len(page.all("img")), 2)
                self.assertFalse(page.all("script") or page.all("form") or page.all("style"))
                alternates = {x["hreflang"]: x["href"] for x in page.all("link") if x["rel"] == "alternate"}
                self.assertEqual(alternates, {"en": SITE+en, "es-AR": SITE+ar, "x-default": SITE+en})
                canon = [x["href"] for x in page.all("link") if x["rel"] == "canonical"]
                self.assertEqual(canon, [SITE + slug])
                ids = [x["id"] for _, x in page.tags if "id" in x]
                self.assertEqual(len(ids), len(set(ids)))
                for _, attrs in page.tags:
                    if "aria-labelledby" in attrs:
                        self.assertIn(attrs["aria-labelledby"], ids)
                for image in page.all("img"):
                    self.assertTrue(image["alt"] and (source.parent / image["src"]).is_file())
                hrefs = [item["href"] for item in page.all("a") + page.all("link")]
                for href in hrefs:
                    if href.startswith("#"):
                        self.assertIn(href[1:], ids)
                    elif not href.startswith("https://"):
                        self.assertTrue((source.parent / href).is_file(), href)
                web = for_web(source, source.relative_to(NEW).as_posix()).decode()
                self.assertNotIn('index.html"', web)
                self.assertIn(f'href="{SITE+SHARE if slug == AR_SHARE else ar if slug == AWAY else en}"', web)
                self.assertIn('href="https://github.com/maskarauder/MicDrop/releases/latest"', web)
                self.assertIn('id=com.maskarauder.micdrop', web)
                self.assertIn('id6834570593', web)
                if slug in (AWAY, AR_AWAY):
                    for label in ("Reconnect", "Scan pairing QR", "Send microphone", "Undeafen", "TURN"):
                        self.assertIn(label, web)
                    self.assertIn("REMOTE_ACCESS.md#connect-the-apps", web)
                if language == "es-AR":
                    self.assertTrue(any("gl=AR" in h for h in hrefs))
                    self.assertTrue(any("apps.apple.com/ar/" in h for h in hrefs))

    def test_localize_original_sharing_guide(self):
        original = (
            f'<link rel="canonical" href="{SITE}{SHARE}">'
            '<h1 itemprop="headline">A newer headline</h1><p>Keep me</p>'
        )
        page = update_page(MULTI, original)
        self.assertIn("A newer headline", page)
        self.assertIn("<p>Keep me</p>", page)
        self.assertEqual(page.count('rel="alternate"'), 3)
        for lang, slug in (("en", SHARE), ("es-AR", AR_SHARE), ("x-default", SHARE)):
            self.assertIn(f'hreflang="{lang}" href="{SITE}{slug}"', page)
        self.assertIn(f'href="{AR_SHARE}"', page)
        with self.assertRaises(ValueError):
            update_page(MULTI, page)
        with self.assertRaisesRegex(ValueError, "language"):
            update_page(MULTI, '<link hreflang="pt">' + original)

    def test_directory_keeps_prior_cards_and_exposes_search_terms(self):
        sharing = f'<a class="guide-card" href="{SHARE}" data-guide-card data-category="Get connected"></a>'
        original = '35 practical guides' + '<a data-guide-card href="/"></a>' * 34 + sharing
        updated = update_page(GUIDES, original)
        self.assertEqual(updated.count(" data-guide-card "), 36)
        self.assertIn("36 practical guides", updated)
        self.assertIn(sharing, updated)
        self.assertIn(f'href="{AWAY}" data-guide-card', updated)
        self.assertIn("export alert", updated)
        self.assertIn("remote desktop", updated)
        with self.assertRaises(ValueError):
            update_page(GUIDES, original.replace("35 practical", "36 practical"))
        with self.assertRaises(ValueError):
            update_page(GUIDES, original + '<a data-guide-card href="/extra"></a>')

    def test_preserve_sitemap_and_require_published_sharing_page(self):
        old = (
            f"<urlset><url><loc>{SITE}/micdrop/</loc></url>"
            f"<url><loc>{SITE}{SHARE}</loc></url><url><loc>{SITE}/keep/</loc></url></urlset>"
        )
        updated = update_page(SITEMAP, old)
        self.assertTrue(updated.startswith(old.removesuffix("</urlset>")))
        for slug in NEW_ROUTES:
            self.assertEqual(updated.count(f"<loc>{SITE}{slug}</loc>"), 1)
        with self.assertRaises(ValueError):
            update_page(SITEMAP, updated)
        with self.assertRaises(ValueError):
            update_page(SITEMAP, old.replace(SHARE, "/elsewhere/"))

    def test_avoid_overwriting_existing_clean_route(self):
        with TemporaryDirectory() as name:
            base = Path(name)
            existing = (base / "site" / AWAY.strip("/")).with_suffix(".html")
            existing.parent.mkdir(parents=True)
            existing.write_text("Published", encoding="utf-8")
            with self.assertRaisesRegex(ValueError, "already exists"):
                stage(base / "site", base / "out")
            self.assertFalse((base / "out").exists())

    def test_refuse_changed_copy_and_prior_destinations(self):
        with TemporaryDirectory() as name:
            base = Path(name)
            source, output = base / "site", base / "staged"
            (source / "micdrop").mkdir(parents=True)
            content = '<meta name="description" content="New product description">'
            product = source / "micdrop/index.html"
            product.write_text(content, encoding="utf-8")
            with self.assertRaisesRegex(ValueError, "New text"):
                stage(source, output)
            self.assertFalse(output.exists())
            self.assertEqual(product.read_text(encoding="utf-8"), content)
            output.mkdir()
            with self.assertRaises(ValueError):
                stage(source, output)
            with self.assertRaises(ValueError):
                stage(source, source / "output")

    def test_refuse_existing_translation(self):
        with TemporaryDirectory() as name:
            base = Path(name)
            existing = base / "site" / AR_SHARE.strip("/") / "index.html"
            existing.parent.mkdir(parents=True)
            existing.write_text("Current regional page", encoding="utf-8")
            with self.assertRaisesRegex(ValueError, "already exists"):
                stage(base / "site", base / "out")
            self.assertFalse((base / "out").exists())
