# One PC, two pairs of headphones · Argentina and English

This is a static website change for the maintainer of [maskarauder.com](https://maskarauder.com/micdrop/). It lives on a separate branch so it can be reviewed without adding deployment tooling to the MicDrop app. The two URLs below are proposed paths. No website deployment or store submission is part of this package.

| Guide | Proposed URL path |
| --- | --- |
| [Español rioplatense para Argentina](public/es-ar/guias/escuchar-audio-pc-en-dos-celulares/index.html) | `/es-ar/guias/escuchar-audio-pc-en-dos-celulares/` |
| [English](public/guides/share-pc-audio-with-two-phones/index.html) | `/guides/share-pc-audio-with-two-phones/` |

Open either HTML file in the extracted package to preview it. The stylesheet and app screenshots are included. The two pages work without JavaScript, tracking, forms or third-party fonts. The Argentine guide uses local store destinations, separates the desktop download from paid store purchases and keeps the real English button names.

## Integrate with a staged export

Start with a **fresh copy** of the site's rendered static files. Keep the published directory and a rollback copy separate. In this example, `../export` is the input and `../changes` is a new folder outside it. Python 3.10+ is sufficient.

```sh
python -B -m unittest -v test_stage
python -B stage.py ../export ../changes
```

The output is a **ten-file overlay**. Apply it to a staging copy of the full site. Publishing it alone would omit the rest of the website.

- Two guides, two untouched phone screenshots and one scoped stylesheet under `assets/micdrop-share/` and the two new paths above. No inline styles or scripts are needed.
- Four existing pages gain links to both guides. The product page also explains the free desktop app, the paid store downloads and the separate microphone cable above the store buttons. Its search description and two social descriptions use the same distinction.
- The sitemap keeps its existing entries and adds two URLs. The pages follow [Google's localization guidance](https://developers.google.com/search/docs/specialty/international/localized-versions) with self-canonical links, reciprocal English and es-AR alternates, and English as the fallback. A visible language switch lets visitors choose.

If the source uses templates or generated files, port the edits into those templates before rebuilding. [stage.py](stage.py) contains the exact copy in `META`, `HERO` and `LINKS`. No existing page is redistributed here. The script requires the four paths it names, declines to replace changed product text and does not write to the input. It needs neither credentials nor internet.

## Verification and release

On a December 27 snapshot the staged sitemap grew from 51 distinct URLs to 53. The four existing pages kept every original link. Both guides passed browser checks from 320 to 1440 CSS pixels, keyboard access to the main content, language switching, expandable answers and all 14 external destinations. Automated accessibility checks found no violations in the tested rules. Contrast required a separate check. Test the final site with a screen reader before rollout.

The unedited connected screens come from the [Android emulator](https://github.com/maskarauder/MicDrop/actions/runs/52147487859) and [iPhone simulator](https://github.com/maskarauder/MicDrop/actions/runs/52147487930) on the [capture branch](https://github.com/maskarauder/MicDrop/pull/249). Both show the optional microphone enabled. The caption tells listeners they can keep it off. Refresh captures if the release changes these controls.

After staging, check the links on both mobile and desktop. Publish through the site's normal workflow. Confirm the two clean URLs return 200, check the canonicals and rendered text, then inspect the links and sitemap in Search Console. Use the normal store URLs until the [Argentina campaign pages](https://github.com/maskarauder/MicDrop/pull/251#issuecomment-8127418251) have been approved. The Apple campaign URL is shareable outside Argentina. Never replace the entire shared Spanish listing with Argentine copy.

For rollback, revert the four existing pages and sitemap together and remove only the five new files. Preserve newer changes. No changes to product binaries, pricing, permissions, store settings or analytics are required.
