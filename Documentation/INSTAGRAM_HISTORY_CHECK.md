# Instagram history access check

> Current-status note, 31 December 2026: preserve the dated evidence below as historical. The app now has free-only OpenRouter Chat and minimum Profile audit; current model is nvidia/nemotron-3.5-lightning:free. Chat and audit sample up to 10 recent posts without the Analytics publication-date cutoff; full-history AI analysis is not implemented. Older availability/candidate descriptions are not current provider guarantees. See PROJECT_HANDOFF.md for current state.

Verified live on 16 November 2026 at 07:52 UTC (10:52 Asia/Riyadh), using the saved connection for @glowithuzma and Graph API v27.0. This was a read-only check. No draft, Analytics filter, authorization setting or publication was changed. The temporary audit code was removed afterward.

## Result

- 254 distinct media IDs returned across three cursor pages: 100, 100 and 54.
- Pagination reached the end of the available results. No since/until date filter was sent.
- Oldest returned publication: 4 June 2021, 10:45:45 UTC.
- Newest returned publication: 29 October 2026, 12:51:33 UTC.
- Returned formats: 98 images, 46 carousel albums, 110 video media items. VIDEO is the returned API type; this does not establish a Reel classification for every item.
- ID, publication timestamp, media type and caption were requested. Captions were present on all four sampled posts. Caption availability was not individually assessed across all 254 items.

## Sampled older-post insights

| Publication | Media ID | Metadata/caption available | Insight response |
|---|---|---|---|
| 2021-06-04 | 17875618268407531 | Yes | HTTP 200; 7 requested metrics returned |
| 2023-10-28 | 18013905691794542 | Yes | HTTP 200; 7 requested metrics returned |
| 2024-10-15 | 17876578017173146 | Yes | HTTP 200; 7 requested metrics returned |
| 2026-10-29 | 17916320691496293 | Yes | HTTP 200; 7 requested metrics returned |

The requested metrics were reach, views, likes, comments, saved, shares and total_interactions. This verifies that older post insights are retrievable for these samples; it does not verify every post, establish complete historical measurement coverage, or establish access to daily account insights back to 2021. Some returned values are zero, and some metric totals do not reconcile; do not infer missing historical activity or causal explanations from these values alone.

## Discrepancy to preserve

The profile's media_count returned 236, while the paginated media edge returned 254 distinct IDs. The cause is unverified. Report 254 as the items retrieved in this check, not as an independently reconciled count of visible profile posts. Do not discard items or invent an explanation to force agreement.

## Effect on the AI work

The current Analytics media handler deliberately requests only the selected 7/30-day publication window. That filter is an application choice, not the limit of the tested account's accessible media history. As of the 19 December code review, Chat retrieves an optional sample of up to 10 recent posts without that date cutoff. Full-history retrieval and relevant older-post selection for AI are not implemented.

For future expansion beyond the current Chat sample, select relevant older captions/posts through an appropriate history retrieval path. Keep daily account-insight retention, post lifetime metrics, media-file availability, and captions as separate capabilities. This check did not download image/video files or validate their URLs. The Analytics UI and its filters remain unchanged.
