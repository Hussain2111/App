# Trellis Project Handoff

## Current checkpoint - 31 December 2026

- Sprints 1-5 have working baselines; Sprint 6 minimum Profile audit is closed by user instruction and supported by supplied live results. AI output remains experimental.
- Audit includes profile/bio, caption patterns, Go-calculated counts/activity/rankings, one recommendation with a Go-supplied source excerpt, coverage/freshness and editable Chat prefill with no automatic sending. It samples up to 10 recent posts; images, videos and comment text are not analyzed. Older-post selection and follower-change observations remain open.
- Current free model is nvidia/nemotron-3.5-lightning:free. Explicit :free validation, zero price caps and disabled fallbacks remain. JSON mode with a 512-token budget is used for the combined content/recommendation response; ordinary Chat/bio calls retain 256. AI failures preserve calculated data. Supporting excerpt selection guarantees source text presence, not the quality of advice.
- User confirmed the audit-to-Chat handoff and a reply. Chat mixed biography/caption sources and repeated identical before/after text; AI-OUTPUT-QUALITY records this deferred issue. Discuss button/helper spacing is deferred UI polish.
- VS Code F5 launcher uses forceful process-tree shutdown, bounded port-release retries and Ctrl+Break/Ctrl+C cleanup. Syntax/configuration and simulated lifecycle checks passed; live toolbar Stop/Restart remains unconfirmed. A normal terminal launcher is controlled by Ctrl+C, not the debug toolbar.
- Active work: Sprint 7 Hot Topics; source feasibility and requirements reviewed, no live topic/news integration implemented. Sprint 8 Competitors and Sprint 9 real Overview opportunities remain unfinished. The 31 December deadline has arrived with the agreed MVP incomplete; no replacement date is agreed.
- Next: establish a permitted free source path for relevant topics and official Instagram/Edits updates, retaining sources and publication/retrieval dates. Competitor-derived evidence depends on Sprint 8. Never label invented suggestions as measured trends. Keep publishing disabled.
- This checkpoint packages current source, tests, launcher and documentation. Historical dated notes below retain earlier decisions and superseded states. Do not read older pending checks as a new requirement to redo confirmed work.

## Development launcher controls - 31 December 2026

Changed the all-services VS Code launch from polite to forceful process-tree termination, as Windows console services may survive polite shutdown. Added bounded port-release retries for Restart and Ctrl+Break handling in scripts/dev.cjs. No unrelated port-owning processes are killed. Syntax/configuration checks and simulated lifecycle checks passed for owned-tree cleanup, transient port conflicts and persistent conflicts. Actual Stop/Restart toolbar behavior requires the next user F5 launch; typing the launcher command in a normal terminal does not make it controlled by the debug toolbar. Stop manually launched instances once before using F5.

## Sprint 6 minimum closeout / Sprint 7 start - 31 December 2026

Closed the minimum Profile audit feature sprint at the user's explicit request. User-supplied live output confirms the profile/bio assessment, caption observations, Go-calculated counts and rankings, recommendation with source excerpt, and editable Chat context transfer followed by a user-initiated reply. Recent backend tests and Angular template checks passed; Chat tests covered prefill without automatic sending. This is a working experimental baseline, not final acceptance of every audit requirement. Relevant older-post selection and follower-change observations remain open.

Recorded the Chat source-mixing / identical before-after example under AI-OUTPUT-QUALITY in BACKLOG.md. Do not spend the next sprint polishing it.

Active work is now Sprint 7: Hot Topics. Requirements are BR-10/11 and DISC-01 through DISC-05 plus NEWS-01. Current page is still static/prototype: real attributable topic sources, saved/pass state, idea discussion/planning and official Instagram/Edits updates need implementation. First establish a permitted, free source path; generated ideas alone are not measured trends. Competitor-derived evidence remains dependent on Sprint 8 and must not be invented. No Hot Topics implementation was performed during this closeout. The 31 December target has arrived with Sprints 7-9 unfinished; no revised release date is agreed.

## Recommendation evidence selection - 31 December 2026

A live audit returned caption observations but failed its exact-copy quote check. Replaced model-copied quotes with a model-selected zero-based index into Go-provided source excerpts. Go validates the index and supplies the actual supporting excerpt (up to 240 Unicode characters) from the bio or a caption; the model cannot rewrite that evidence. JSON mode, zero-price restrictions and partial-result recovery remain. This guarantees source text presence, not recommendation quality; live usefulness still needs review.

## Audit response repair - 30 December 2026

Reproduced a labelled plain-text response despite a JSON prompt; strict decoding rejected it and both cards showed errors. The content/recommendation call now explicitly requests JSON mode and uses a 512-token limit; ordinary Chat/bio requests retain 256. Live representative JSON-mode request succeeded with reported cost 0. Free-only model validation, zero price caps and no fallbacks remain. Truncated replies are rejected, and exact supporting-quote checks remain. Once posts/profile are loaded, an AI error returns the calculated sample data plus a public AI error so counts/rankings stay visible and retry remains available; invalid quotes suppress the recommendation. Runtime verification with the creator's signed-in audit remains necessary.

## Profile audit Chat connection - 30 December 2026

Discuss with Chat now appears only for a loaded recommendation. It passes the recommendation, exact supporting quote, biography, caption observations and sample/date limits through Angular navigation state (not URL query parameters). Chat opens a new blank conversation with all context and a suggested question in the editable composer. Nothing is submitted until Send; normal per-user conversation storage starts after a successful reply. This uses the existing Chat request/storage flow. No backend or AI pricing changes were needed. A prefill that has not been sent is not saved and may be lost on browser reload. Live creator walkthrough remains pending.

## Recommended improvement card - 30 December 2026

The content assessment now also uses the signed-in account's saved biography and returns one recommendation plus an exact supporting quote in the same AI call. Go rejects empty findings and quotes absent from the supplied bio/captions. The quote check establishes text presence, not advice quality. The card displays the suggestion, quote, caption count and retrieval timestamp, with loading/error/unavailable states. No additional AI request or paid route was added. Live review remains pending; finding-specific Chat context remains unfinished.

## Content assessment correction - 30 December 2026

Go now calculates format counts (including unknown), caption availability, UTC monthly publication counts and the sample metric leaders. These appear separately from the caption description. The AI receives only nonempty caption strings, not post formats, dates or metrics, and is instructed not to count posts or infer sponsorship or unseen video contents. Empty/missing-caption samples skip AI. Relevant older history remains outside this sample.

## Profile audit content observations - 28 December 2026

The user confirmed bio assessment works. Added signed-in POST /profile/assess-content using the existing Chat retrieval of up to 10 recent posts, lifetime metrics, calculated rankings and mismatch notes. AI describes supported caption topics/style, formats/activity and performance observations. Empty samples skip AI. Go supplies actual sample count, publication range and retrieval time. Angular shows loading, error/retry, result and scope limits; assessment requests run only in the browser. Free-only restrictions remain unchanged.

The separate Recommended improvement card and finding-specific Chat flow remain unfinished. Relevant older-post selection is not implemented. Live creator verification of content observations is pending.

## OpenRouter repair — 28 December 2026

The prior explicit free model returned HTTP 404 / Provider returned error in live checks despite remaining in the model catalogue. Switched the Go default and local OPENROUTER_MODEL to `nvidia/nemotron-3.5-lightning:free`. A live short biography assessment succeeded and OpenRouter reported cost 0. Explicit `:free` validation, zero prompt/completion/request/image price caps and disabled fallbacks remain unchanged. No paid fallback or automatic router was introduced. Restart Go to reload local configuration. This verifies one live request, not ongoing availability or answer quality.

The user confirmed the profile snapshot displays correctly. Bio assessment now has a Go handler, proxy entry, Angular request and result/error display, plus server-side stage/timing/error logs. The provider replacement still needs confirmation through the signed-in audit page after restart. The remaining audit findings, content observations, evidence/freshness and finding-specific Chat flow remain unfinished. Earlier dated state below is historical.

## Current status — 19 December 2026

This section takes precedence over dated historical notes below. Source: current local code review and earlier recorded user checks; no fresh application run, live API request or test suite was performed for this status update.

| Feature sprint | State | Delivered / remaining |
|---|---|---|
| 1 — Identity and Instagram connection | Working baseline | Sign-in, onboarding, saved Instagram connection and session persistence; account lifecycle and release checks remain in the backlog |
| 2 — Analytics | Working baseline | Week/month trends, follower changes, period-filtered ranked posts and audience breakdown; live demographic availability depends on the account |
| 3 — Overview metrics | Working baseline | Current followers and reach, views and interactions for 30 completed UTC days |
| 4 — Content Planner | Working baseline | Owned persistent drafts, multiple image/video uploads, previews, explicit save confirmation, reopening, editing, deletion and calendar markers; one draft per date |
| 5 — AI Chat | Working / experimental | Free-only OpenRouter, saved conversations, follow-up context and optional sample of up to 10 recent Instagram captions and lifetime metrics |
| 6 — Profile audit | In progress | Go profile retrieval/storage and Angular snapshot display are written; runtime verification, bio assessment, content observations and practical recommendations remain |
| 7 — Hot Topics | Prototype | Static ideas and layout exist; real attributable source integration remains |
| 8 — Competitors | Prototype | Search/comparison layout exists; verified account retrieval, qualification and comparisons remain |
| 9 — Genuine Overview opportunities | Not implemented | Four labelled fictional notes still need replacement with suggestions based on actual content evidence |

These are the user's agreed feature sprints, replacing the older combined Sprint 2 / Sprint 2B numbering. Five working baselines do not mean five ninths of the total effort or final BRD/SRS acceptance is complete.

- Deadline: 31 December 2026; 12 calendar days remain as of this review. Delivery is at risk with four feature areas unfinished and integration/acceptance checks still needed. No measured velocity supports a reliable completion percentage or guaranteed finish date.
- Current work: Sprint 6. Hussain is implementing Profile audit himself; guide and review unless he explicitly requests implementation.
- Next: verify `GET /profile` and the Angular snapshot, then implement the audit's account-based findings and recommended improvement. Review the parent Dashboard's period-less media request, which can produce an unrelated error on the audit tab.
- AI usage remains strictly $0. The backend accepts explicit `:free` models, applies zero provider price caps and disables fallbacks. These request controls do not establish an account-level spending cap. Free access and answer quality remain experimental.
- Chat currently uses up to 10 recent posts, without the Analytics publication-date cutoff. It does not analyze full history, actual images, videos or comment text. Unsupported advice, presentation and feedback improvements remain deferred; their presence must not be mistaken for reliable evidence.
- Planner saves draft text in SQLite and media under `Backend/uploads/drafts`, served through authenticated routes. Its date is a planning date only. Publishing, scheduling and automated posting remain disabled and out of current MVP scope.
- Keep the new-draft flow: edit → preview/discard → confirm/go back. Viewing an old draft offers delete/close/edit; saving follows an explicit edit and preview, not the initial read-only preview.
- Defer output polish, reply feedback, alternate charts, graph comparison, independent Top posts metric selection, caching/concurrency and richer calendar draft identification.
- Significant Planner, Chat, Profile and documentation changes remain uncommitted locally. The last local commit is `8b242af`; no remote comparison or push was performed for this review.

## 22 November 2026: Current scope (takes precedence over older planning)

The user will implement Profile audit themselves. The assistant's initial snapshot changes were reverted at the user's request on 22 November 2026. That describes the 22 November state; the current snapshot now has user-written profile data wiring. Guide and review their work; do not implement further Profile audit changes without an explicit request.

The user wants only the minimum working functionality before 31 December 2026. Remaining feature priorities are Profile audit, Hot Topics, Competitors, and replacing the four Overview opportunity placeholders with genuine AI suggestions based on the user's content history. Start with Profile audit's agreed requirements and design. Reply feedback (Useful / Not useful, optional comment and model linkage) is now deferred under AI-REPLY-FEEDBACK in BACKLOG.md; output refinement remains deferred under AI-OUTPUT-QUALITY. Do not continue expanding Chat or polishing its answers before these feature priorities. AI must remain strictly $0, and publishing stays disabled. Genuine notes must retain the editable Chat-prefill flow and must not submit automatically.

## 18 November 2026: AI update (takes precedence over older status below)

Budget is strictly $0. OpenRouter integration initially used a paid DeepSeek route; this was a mistake, not authorization for paid usage. The backend and local model setting now use `nvidia/nemotron-3-ultra-550b-a55b:free`. Only explicit `:free` model IDs are accepted. Requests set provider price caps to zero for prompt, completion, request and image prices, disable fallbacks, and stop with a user-visible error when free access fails. No credit purchase or paid fallback is authorized. These request controls were checked with mocked provider tests. The separate OpenRouter key-level spending cap has not been changed; updating it requires dashboard access or a management key. Do not claim the account cap is configured.

Chat has signed-in Go/Angular requests, permanent instructions, the last 10 saved conversation turns as context, and an optional sample of up to 10 recent Instagram captions/lifetime metrics with Go-calculated rankings. The sample has no one-month cutoff but is not full-history analysis; images/video are not sent. Conversations and successful replies now save in SQLite and reload per user; deletion is stored. General chat, follow-up context and account sample were manually checked before the free-model switch; conversation refresh was confirmed by the user. Subsequent user trials received free-model replies but exposed unsupported suggestions; see AI-OUTPUT-QUALITY. This does not establish reliable answer quality. No live provider calls were made while applying the free-only restriction.

Updated 15 November 2026, Asia/Riyadh. This handoff preserves decisions and current implementation status. Older sections below describe earlier milestones; use this current-state summary first.

## Historical state — 15 November 2026

Sprint 1 account connection and session persistence work is retained. Its regression test now checks that the saved Instagram link survives sign-out, a new session, and backend restart; this uses a seeded connection, not a live Meta authorization.

Sprint 2 Analytics now has week/month metric trends, follower changes, period-filtered paginated posts ranked by the selected metric, and selectable follower/reached/engaged demographics. The user checked the frontend. Automated checks cover request construction and errors; availability of each live demographic combination remains account-dependent. Overview displays current followers and 30 completed UTC-day totals for reach, views and total interactions. Its opportunity notes remain labelled samples pending AI integration.

Profile audit is deferred by user request. Its requirements and wireframe were reviewed; no analysis or AI recommendations have been implemented. Period comparison, alternative demographic charts, a separate Top posts metric selector, caching and concurrency are deferred. Daily trend totals currently run sequentially; do not restore the removed optimization abstractions without agreement. The developer wants small, understandable changes and explanations of why they are needed.

Planner is now a frontend prototype: double-click a date (or press Enter) to open an editor overlay, select multiple local images/videos, enter content manually, preview, save temporarily, reopen, edit or delete. The chosen calendar date is fixed for that draft. One temporary draft per date is supported. Drafts/files exist only in component memory and disappear on refresh or leaving Planner. No upload service, database storage, scheduling, publishing, or AI generation exists. There is no separate saved-drafts list; use calendar markers to reopen previews.

Next: user review of the Planner UI, then agree the smallest persistent manual-draft backend step. The user specifically restricted the latest Planner work to frontend changes. Do not implement its backend without new authorization. The December deadline remains 31 December 2026; the full original product scope is not complete.

## Reading order

1. [Documentation guide](README.md) for the active documents and their authority.
2. [Sprint 1 closeout](Trellis_Sprint_1_Closeout.md) for implemented behavior, startup instructions, configuration, and verification limits.
3. Use the current feature-sprint table above. The [old Sprint 2 plan](Trellis_Sprint_2_Plan_v0_1.md) is historical scope and acceptance context.
4. [Working backlog](BACKLOG.md) for carryover and remaining product work.
5. [Release roadmap](Trellis_Product_Roadmap_v0_1.md), particularly Section 9, for the current December forecast.
6. [BRD](Trellis_BRD_v1_1.md) and [SRS](Trellis_SRS_v1_1.md) when defining detailed acceptance criteria.
7. [Instagram investigation](../INSTAGRAM-ISSUE.md) only when the original account-discovery issue becomes relevant.

## Product and delivery context

Trellis is an Instagram analysis, growth guidance, and content-planning web application, initially for a skincare/K-beauty creator. The broader product includes account analytics, profile audit, grounded AI Chat, image-led editable content generation, a planner, competitor analysis, combined topic/idea discovery, and official Instagram/Edits updates.

The intended application is iPad-first with usable mobile and desktop flows. Actual data, source timestamps, and coverage matter. Missing information must remain distinguishable from zero. Suggestions should explain their evidence and uncertainty. Publishing requires explicit user approval of the particular content. Free-tier costs and permitted data access constrain future provider choices.

The target date is 31 December 2026. The existing roadmap defines an integrated MVP checkpoint with visible maturity labels and a retained future backlog. Completing the full BRD/SRS is still high risk. As of 19 December, 12 days remain. The earlier 10–20 hours/week assumption has not been reconfirmed, and no measured velocity supports a completion percentage.

## How Hussain prefers to work

- Hussain is learning while implementing. Prefer straightforward changes with an explanation of what each part does and why it belongs there.
- Requests such as “check it” ordinarily call for reading the current files and explaining the remaining issues. Requests such as “do the rest” authorize implementation within that discussed scope.
- Several earlier tasks explicitly required tutorials or remaining code blocks while Hussain did the implementation. Follow the latest request rather than assuming every task should be coded automatically.
- Keep changes proportionate. Extra abstractions, diagnostic files, and tests that mirror implementation make learning harder. Add targeted checks where they establish important behavior.
- Give specific tutorials and exact official links for the actual use case. General documentation landing pages alone have been insufficient.
- Retrieve documentation proactively. If an automated fetch fails and computer use is authorized, inspect it through the available browser. Report any access limitation accurately.
- Analyze syntax, semantics, documented requirements, observed behavior, and unknowns before proposing more tests. Avoid repeated unexplained trial-and-error.
- Do not label a root cause proven because the behavior changed. Retain failed and successful evidence, configuration differences, and uncertainty.
- Preserve the existing architecture when external access fails. The Instagram sprint explicitly required the same Meta app, separate client business portfolio, Unified Login, and no Apify.
- Use filesystem tools for source editing. Computer use is useful for authenticated Meta pages, not a prerequisite to edit local files.
- Keep a backlog for unfinished details and commit coherent milestones. Respect any instruction to commit only while the user implements the next tasks.

These preferences summarize the conversation and can be changed by the user's next explicit instruction.

## Repository and implementation map

| Item | Location or behavior |
|---|---|
| Repository | C:/Users/Hussain/Documents/Projects/Trellis |
| GitHub | https://github.com/Hussain2111/App.git |
| Current branch at handoff | main |
| Frontend | Frontend/, Angular and TypeScript |
| Backend | Backend/, Go net/http and SQLite. Former directory go-sqlite was renamed |
| Main server and routes | Backend/main.go |
| OAuth, encryption, connection and profile handlers | Backend/oauth.go |
| Users and connection schema | Backend/users.go |
| SCS persistence | Backend/session.go |
| Webhook challenge and signed receipt | Backend/webhooks.go |
| One-time encryption-key generator | Backend/cmd/main.go, run with go run ./cmd from Backend |
| Angular authentication | Frontend/src/app/authentication.ts and sign-in/sign-in.ts |
| Dashboard | Frontend/src/app/workspace/dashboard.ts and dashboard.html |
| Initial setup | Frontend/src/app/connect/step1, step2, step3 |
| Development API proxy | Frontend/src/proxy.conf.json |
| ngrok traffic policy | tp.yml |

The current stack is Angular, Go, SQLite, SCS, bcrypt, AES-GCM, and Instagram Unified Login. Older architecture proposals mention PostgreSQL and durable jobs. Those proposals do not require a migration for Sprint 2.

## Working user flows

### Trellis sign-in and initial connection

Registration saves a bcrypt password hash. Successful sign-in creates or renews the Trellis session and updates frontend user state. The frontend then requests the saved Instagram connection. A successful response routes to /dashboard. A connection 404 routes to /step1. Other errors display form feedback.

Step 1 opens /auth/instagram/start. Go validates the Trellis session, creates random OAuth state and an expiry, saves them in SCS, and redirects to Meta. The callback validates the session, state, expiry, and authorization code. It exchanges the code, discovers the authorized Instagram identity, encrypts the token, and upserts the connection. Initial setup proceeds to /step2, which displays the real username and ID, then Step 3 and the dashboard.

Current implementation detail requiring follow-up is that the connection is saved before Step 2's explicit confirmation. The full SRS requires confirmation before completing the link. AUTH-03-GAP records this.

### Returning users and reconnection

The Instagram connection and encrypted provider token live in SQLite and survive Trellis logout. The Trellis session identifies which user's connection to retrieve. A user should normally authorize Instagram during initial setup and keep that connection across visits.

The dashboard fetches /auth/instagram/profile for the live follower count. On a profile-loading error it offers Reconnect Instagram, except that a missing connection offers initial setup. Reconnect uses /auth/instagram/start?return_to=/dashboard. The allowed dashboard destination is stored with the OAuth attempt in the session. Successful reconnection returns to /dashboard. No arbitrary return URL is accepted.

The current button appears for general profile errors as well as credential failures. More precise recovery classification belongs to Sprint 2B. Provider expiry/revocation can require reauthorization even with correct persistent storage.

## Configuration and data durability

Run Go from Backend with `go run .`. Startup loads Backend/.env.instagram.local and Backend/.env.token-key.local. Existing environment variables take precedence. The first file supplies META_APP_SECRET and the webhook verification value. The second supplies TOKEN_ENCRYPTION_KEY as 64 hex characters decoded to 32 bytes. The loader supports quoted or unquoted values, blank lines, and full-line comments.

Generate the encryption key once and keep it consistent across restarts. Encryption uses a fresh nonce for each token. The stored BLOB combines the nonce, ciphertext, and authentication tag. Changing the key does not migrate earlier ciphertext. Preserve the correct key with a separate secure backup if preserving the database.

The database path is relative to Backend's working directory. Starting from an unexpected directory can open a different users.db. Local environment files and databases are ignored by Git. A repository backup alone cannot restore those private local values.

No raw access token, secret, password, encryption key, cookie, or authorization code should be added to this handoff or other project documents. Some credentials were shared during the development conversation. Rotation confirmation remains a backlog task. The full startup and recovery procedures are in the Sprint 1 closeout.

## Meta integration facts and evidence limits

- The implementation uses Instagram API with Unified Login, a Facebook authorization endpoint with a configuration ID, and a Graph API code-exchange endpoint. Retrieve the current official documentation before changing this flow.
- The existing app and the creator's business portfolio remain separate. Transferring the creator's Instagram account into the developer's portfolio was not adopted as a fix.
- The successful callback token was reported as SYSTEM_USER, valid for Trellis, with Instagram permissions. The configuration reported no expiry. Treat that as the observed token metadata and continue handling revoked or invalid access.
- Successful discovery returned the real account glowithuzma. IDs and the historical requests are in INSTAGRAM-ISSUE.md. Application logic must continue deriving the identity from the authenticated connection.
- Graph API Explorer's “not you” warning concerned the token identity compared with the developer logged into Explorer. It did not establish token invalidity.
- PKCE support for this specific configuration was not verified. The implementation relies on its existing state/code flow, and IG-PKCE retains the documentation follow-up.
- Webhook delivery is verified and acknowledged. Business event processing is unfinished. Successful webhook delivery and account discovery are separate observations, with no proven causal explanation for the earlier discovery failure.

## Important incidents to preserve

| Incident | Established conclusion | Remaining uncertainty or follow-up |
|---|---|---|
| Frontend expected JSON but received HTML beginning with DOCTYPE | API routing/proxy configuration needed attention. Verify that a backend route reaches Go before treating it as a JSON decoding issue | Keep new API paths covered by the proxy and restart ng serve when proxy configuration changes |
| SCS could not encode time.Time | The OAuth expiry was changed to an int64 Unix timestamp | Avoid reintroducing unsupported session values without codec support |
| Meta token exchange failed | The working exchange includes the same redirect_uri used for authorization | The original complete upstream error was not retained, so its subcode alone does not prove the full diagnosis |
| Empty assigned Instagram accounts and error 100/33 | Later backend and Explorer requests both returned the account. Restoring the earlier OAuth implementation also succeeded | Root cause unproven. IG-001 remains deferred. Later diagnostic rewrites were not established as necessary fixes |
| Overstrict diagnostic business identity check | It incorrectly required an id field when the request selected client_business_id. Making that extra field optional allowed investigation to continue | This diagnostic fix did not itself resolve the later empty discovery response |
| Webhook verification failed through ngrok | The webhook path needed exemption from interactive Google authentication and email filtering | Current traffic policy still restricts ordinary browser access to the developer |
| Saved token failed decryption | The encryption key changed after the token had been saved. Fresh authorization replaced the encrypted token under the active key | Deliberate future key rotation requires migration or reauthorization |
| OAuth was “not configured” after restart | META_APP_SECRET was absent from the server environment. Local file loading was added | Inherited stale environment values override file changes |
| Sign-in profile lookup never executed | An un-subscribed inner observable was replaced by login → switchMap(fetchProfile) → subscribe | Only connection 404 becomes a missing-connection result. Other errors stay errors |

The extended chronology, comparison experiments, and limits of the discovery investigation are preserved in INSTAGRAM-ISSUE.md. Avoid restarting that investigation without a new failure or an explicit user request.

## Verification state at closeout

- Go tests passed at the November 8 closeout.
- All 31 Angular tests across 14 files passed. A sandboxed attempt initially failed to read temporary files, then an unrestricted rerun passed without code changes.
- The Angular development build passed after the reconnect changes.
- The user confirmed the repaired live flow works. Real identity and follower responses were supplied during development.
- A separately recorded result for every logout/login/restart acceptance step is absent. Further ownership, concurrent callback, and full OAuth failure-path verification remains in BACKLOG.md.

Run relevant checks when implementation changes. An automated test using simulated Meta responses cannot independently prove live provider access.

## Sprint and deadline decisions

Sprint 2 is scoped to the three dashboard tabs. Its first task establishes available data, metric definitions, and coverage. Storage, Overview, Analytics, and Audit follow. A rule-based audit is the proposed first approach. API history, audience fields, and engagement definitions remain to be verified.

Sprint 2 includes basic usable loading, error, and empty states. Sprint 2B concentrates on performance, refresh policy, saved-data reuse, partial recovery, and loading improvements informed by the completed dashboard. Planner work is explicitly separated.

Dates of November 8–14 for Sprint 2 and later windows in the roadmap are proposed. The original longer-term product requirements remain in the BRD/SRS. A missing separate 66-story backlog means a complete story-by-story progress percentage is unavailable. Reforecast after Sprint 2 using actual hours and accepted results.

## Git and documentation history

| Commit | Meaning |
|---|---|
| 4f727a1 | Instagram OAuth discovery and webhook support |
| 8ffccf5 | Persisted connections and live follower-count dashboard |
| 2625e66 | Sprint 1 closeout, backend directory rename, returning-user routing, persistent key configuration, reconnect flow, and documentation snapshot |
| f88d0d8 | Documentation consolidation and December forecast |

These commits were pushed to origin/main. The repository was clean at f88d0d8 before this handoff was added. Check Git for later updates.

Older BRD v1.0, SRS v1.0, and Architecture v0.1 were preserved in 2625e66 before removal from the working folder. Their current successors remain active. Two historical reviews and Sprint 0 are in Documentation/Archive. Wireframes and the original product-owner summary were retained because they provide distinct source/design context.

## Updating and using this handoff

After a milestone, update the current state, next action, verification date, and important decisions here. Keep detailed tasks in BACKLOG.md, sprint acceptance in the sprint document, and long incident evidence in its issue record. Never copy local secrets into Git to make a handoff self-contained.

For a new chat, use the following prompt.

> Open C:/Users/Hussain/Documents/Projects/Trellis. Read Documentation/PROJECT_HANDOFF.md and the linked Sprint 2 plan, closeout, and backlog. Inspect current Git status before editing. Resume with S2-01 capability and dashboard-data mapping. Retrieve current official Meta documentation and preserve the existing Unified Login, Go, SQLite, and Angular architecture. Explain the next implementation step clearly, and follow my current instructions about whether I want a review, tutorial, or code changes.

This handoff is a curated record of useful project knowledge. A verbatim conversation export, if desired, is a separate artifact. It does not contain the private local configuration or database required to restore a running environment.
