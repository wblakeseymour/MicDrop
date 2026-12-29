# MicDrop · Which first impression helps listeners buy?

**Test one question. Can someone tell they can keep listening with the phone locked and the microphone off?** A listener buying a way to hear PC audio should see the mic is optional before seeing an active mic. Start on the store with enough traffic for a test. Keep the price, title, wording and build fixed.

[Download the offline comparison](https://github.com/wblakeseymour/MicDrop/raw/refs/heads/campaign/micdrop-release-check/docs/release-check/compare.html) · [View the source](compare.html) · [Check the public counts](public-downloads.csv)

Open the downloaded file locally. Enter aggregate counts from two completed seven-day periods. Use the same page, country and report filters for both. The comparison has no network requests, uploads, cookies, local storage or account connection. Never paste order reports, IDs, customer data or credentials into it. Keep store totals out of public issues.

## What changed on GitHub

Public counters read on December 28 at 20:05:07 UTC and December 29 at 21:53:41 UTC, 2026. We matched 30 [GitHub release assets](https://docs.github.com/en/rest/releases/assets) by ID, name, tag and release timestamp. The same 25 hours, 48 minutes and 34 seconds apply to every row.

| [Release 0.1.8](https://github.com/maskarauder/MicDrop/releases/tag/v0.1.8) | Earlier | Later | Change | Change across four prior releases combined |
| --- | ---: | ---: | ---: | ---: |
| Windows installer | 10 | 18 | +8 | 0 |
| Windows portable ZIP | 5 | 6 | +1 | 0 |
| Android developer APK | 7 | 10 | +3 | +2 |
| Unsigned iPhone IPA | 14 | 19 | +5 | +6 |
| Linux host | 4 | 5 | +1 | 0 |
| macOS app | 2 | 3 | +1 | 0 |

The Windows installer saw the largest increase on 0.1.8. Keep it easy to find. [Install update](https://github.com/maskarauder/MicDrop/blob/v0.1.8/docs/WINDOWS_DESKTOP.md#L249-L254) uses [that same file](https://github.com/maskarauder/MicDrop/blob/v0.1.8/internal/updater/updater.go#L204-L213). The older releases also saw mobile downloads. GitHub counts can include updates, repeat requests and automation. They cannot tell us how many new customers paired a phone, who bought a store copy or which directory sent them.

No private store or site totals were used. The six selected files exclude manifests, checksums, build records and the separate Mac command-line archive. Older tags are 0.1.7, 0.1.6, 0.1.4 and 0.1.2. Their different release dates and exposure limit comparisons.

## One change to try

1. Confirm what a shopper actually sees today. If the four current images match [the proposed sequence](https://github.com/maskarauder/MicDrop/pull/309) and are in order 01, 02, 03, 04, compare that order against **01, 03, 02, 04**. Show the optional microphone switch before the example with the mic active. Use the same images in both variants. Update stale images separately.
2. Use each store's own experiment results where available. Keep an eye on support questions about microphone permission, paid units and refunds. Stop and investigate if someone thinks a microphone or virtual cable is required for listening. A before-and-after comparison alone cannot identify the cause.
3. For a historical check, compare December 15–21 with December 22–28 once both reports are complete. The December 27 release, the holiday week and overlapping promotion all affect this comparison. For a new post-release baseline, use December 30–January 5 and January 6–12 after the data settles. Use one reporting clock within each source. Record the [scheduled OSSDrop feature](https://github.com/OSSDrop/OSSDrop/pull/292#issuecomment-8197107044) on December 31 only if it goes live.

## Read the numbers separately

- **Website.** The December 28 cached script already defines store click events. Confirm they exist in your dashboard. Use total page views and event hits on the same page. One visitor can click twice, so events per 100 views can exceed 100. A release-page click is a different event. Links directly to a store bypass these pages.
- **iPhone.** [Apple's conversion rate](https://developer.apple.com/help/app-store-connect-analytics/reference/metrics-definitions/) uses unique device impressions and includes total downloads and pre-orders. For actual paid units use [Sales and Trends](https://developer.apple.com/help/app-store-connect/measure-app-performance/view-units-proceeds-sales-and-pre-orders/) and the [Summary Sales Report](https://developer.apple.com/help/app-store-connect/reference/reporting/summary-sales-report). Separate positive paid app units from free transactions, updates, redownloads and refunds. Exclude bundle adjustments. Count full unit reversals separately and review partial refunds in the source report.
- **Android.** [Google Play's listing click-through rate](https://support.google.com/googleplay/android-developer/answer/9859173?hl=en) can include Open and Pre-register. Inspect Install clicks separately where available. For purchases use the [sales report](https://support.google.com/googleplay/android-developer/answer/6135870?hl=en), filter to this paid app and count distinct charged orders and distinct fully refunded orders separately. Do not count fee lines, partial refunds or duplicate order lines as additional purchases or full returns.
- **Referrals.** For a future Apple post, generate a [campaign link](https://developer.apple.com/help/app-store-connect-analytics/acquisition/campaign-links/) in the developer account. Apple applies time and volume thresholds. On Play, use the source and campaign breakdown for eligible referral traffic. Leave absent or suppressed values blank. Unmarked posts cannot be assigned sales retroactively.

A rise in page traffic alone warrants no pricing change. If visits rise while clicks per 100 views fall, test clearer compatibility and download choices on that page first. If clicks rise while paid units stay flat, check store availability, requirements and the first screenshots before seeking more directories. If paid purchases rise alongside full refunds, look for first-pairing and no-sound complaints before scaling the pitch.
