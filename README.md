# MicDrop listening guides for English and Argentina

The [English guide for two to four phones](https://maskarauder.com/guides/share-pc-audio-multiple-phones/) is already public. **Keep its URL and content.** This revision replaces the earlier two-page package. It adds an Argentine version of that guide plus two pages on hearing PC sound away from your desk. It also clarifies which downloads are free before visitors reach the store buttons.

| Preview after extracting the ZIP | Proposed site path |
| --- | --- |
| [Hear an export finish in another room](public/guides/hear-pc-audio-away-from-your-desk/index.html) | `/guides/hear-pc-audio-away-from-your-desk/` |
| [Escuchá la compu desde otra habitación](public/es-ar/guias/escuchar-la-compu-desde-otra-habitacion/index.html) | `/es-ar/guias/escuchar-la-compu-desde-otra-habitacion/` |
| [Una compu, dos pares de auriculares](public/es-ar/guias/escuchar-audio-pc-en-dos-celulares/index.html) | `/es-ar/guias/escuchar-audio-pc-en-dos-celulares/` |

The three new pages work without JavaScript, trackers, forms or third-party fonts. The Argentine pages use local store links and the English labels people see on screen. The two articles on leaving the room explain the difference between a sound and a silent banner, a remote desktop session and off-network audio. No app release, website deployment or store submission is included.

## Try it on a copy

Open any of the three HTML files in the extracted package to preview it. The stylesheet and phone images are included. The English link on the Argentine sharing page goes to the live website. The integration step changes links between local HTML files into clean site URLs.

Use Python 3.10+ in this directory. Start with a fresh static export of the entire website in `../export`, separate from this package and production. Choose a new destination outside that export.

```sh
python -B -m unittest -v test_stage
python -B stage.py ../export ../changes
```

The result is a **16-file overlay**. Apply it only to a separate staging copy of the full website. Publishing the overlay by itself would omit the rest of the site. If the site uses a generator, apply the same changes in its templates, then rebuild and compare the output.

- Six files are new. They include the three articles, the two original app screenshots and a shared stylesheet.
- The product page identifies the free Windows app, one-time phone purchases and audio cable requirement for the microphone. The page description and two social descriptions distinguish the store purchases from the free host.
- The Android, iPhone and product pages link to both away-from-desk guides. The guide directory gains one English card with searchable terms including “export alert” and “remote desktop”. The number of English guides increases from 35 to 36, so 13 references across six pages change, including the home page metadata.
- The existing English sharing page gains a visible language switch and alternate links. Both language pairs use [Google’s language annotations](https://developers.google.com/search/docs/specialty/international/localized-versions), with a canonical URL for each language, reciprocal alternates and English as the fallback.
- The sitemap keeps all existing entries and adds three. Update modification dates through the normal publication process.

The [staging script](stage.py) reads nine existing HTML files and the sitemap. It stops on changed product text, unexpected guide counts, missing anchors, a previous translation or an existing destination. It never writes to the input. Review any newer content before adapting the script. No existing website page is included in the ZIP.

## Checks before publication

On the December 27 export the sitemap grew from 52 to 55 distinct entries. All nine edited pages retained every original link and control. All 21 external destinations tested returned HTTP 200. The three new pages passed local browser checks at ten widths from 320 to 1440 CSS pixels, 200% text at 320 pixels, keyboard skips, expandable answers and language navigation. The automated accessibility scan reported no violations in the tested rules at 390 and 1280 pixels. Contrast was checked separately for the base color palette.

The unedited screens come from the [Android emulator](https://github.com/maskarauder/MicDrop/actions/runs/52147487859) and [iPhone simulator](https://github.com/maskarauder/MicDrop/actions/runs/52147487930) on the [capture branch](https://github.com/maskarauder/MicDrop/pull/249). Both show the optional microphone enabled. The caption explains how to listen with it off.

Check the final rendered pages with a screen reader and the actual guide search. Confirm that all four URLs in the language pairs return 200 without redirects, then inspect the pages and sitemap in Search Console. Keep the standard store links until any [Argentina campaign pages](https://github.com/maskarauder/MicDrop/pull/251#issuecomment-8127418251) are approved. Leave the general Spanish listings intact.

For rollback, revert the edits on the nine existing pages and sitemap together. Remove only the six new files. Preserve any subsequent changes.
