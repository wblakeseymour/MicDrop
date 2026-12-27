# SPDX-License-Identifier: MPL-2.0
from html.parser import HTMLParser
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest

from stage import AR, EN, NEW, SITE, stage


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
        for slug, language in [(AR, "es-AR"), (EN, "en")]:
            with self.subTest(language=language):
                source = NEW / slug.strip("/") / "index.html"
                page = Page(source)
                self.assertEqual(page.all("html"), [{"lang": language}])
                self.assertEqual(len(page.all("h1")), 1)
                self.assertEqual(len(page.all("details")), 4)
                self.assertEqual(len(page.all("img")), 2)
                self.assertFalse(page.all("script") or page.all("form") or page.all("style"))
                alternates = {x["hreflang"]: x["href"] for x in page.all("link") if x["rel"] == "alternate"}
                self.assertEqual(alternates, {"en": SITE+EN, "es-AR": SITE+AR, "x-default": SITE+EN})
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
                if slug == AR:
                    self.assertTrue(any("gl=AR" in h for h in hrefs))
                    self.assertTrue(any("apps.apple.com/ar/" in h for h in hrefs))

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
            existing = base / "site" / AR.strip("/") / "index.html"
            existing.parent.mkdir(parents=True)
            existing.write_text("Current regional page", encoding="utf-8")
            with self.assertRaisesRegex(ValueError, "already exists"):
                stage(base / "site", base / "out")
            self.assertFalse((base / "out").exists())
