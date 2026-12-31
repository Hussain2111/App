# Trellis AI: first examples to test

> Current-status note, 31 December 2026: preserve the dated evidence below as historical. The app now has free-only OpenRouter Chat and minimum Profile audit; current model is nvidia/nemotron-3.5-lightning:free. Chat and audit sample up to 10 recent posts without the Analytics publication-date cutoff; full-history AI analysis is not implemented. Older availability/candidate descriptions are not current provider guarantees. See PROJECT_HANDOFF.md for current state.

Drafted 16 November 2026; historical example pack. Reviewed 19 December: subsequent user trials and an experimental OpenRouter Chat integration exist. The proposed answers below are not an accepted benchmark or evidence of reliable model behavior. See PROJECT_HANDOFF.md for current status and BACKLOG.md for deferred output improvements.

## First task

Help the creator understand available post results and choose a sensible next content action. Start with examples 1–4 before expanding into content generation, Profile audit, Hot Topics or Competitors.

## Evidence we already have

These are historical Graph API responses supplied in the development conversation. They are not current measurements or the complete account history.

| Snapshot | Known information |
|---|---|
| Post A: 17916320691496293 | Published 29 October 2026. A video/Reel discussing Vitamin C sensitivity and an AM/PM product routine. Lifetime views 2,244; reach 1,884; likes 26; comments 12; saves 12; shares 2; reported total interactions 56. The individual interaction counts add to 52. The discrepancy is unresolved. |
| Post B: 18026576954910130 | Lifetime views 73; reach 69; likes, comments, saves, shares and total interactions all zero in the supplied response. Its publication date and content are not included in this example set. |

Do not merge later changing measurements into these snapshots. A live test must record the data supplied at that time. Neither example establishes why a post performed as it did. Do not use the fictional Overview opportunity notes as evidence.

## 1. Answer a straightforward performance question

**User asks:** Which of these two posts got more views?

**Give the AI:** The two snapshots above.

**A useful answer:** Post A has more lifetime views: 2,244 versus 73, a difference of 2,171. Identify the posts and say the comparison covers these two supplied posts only.

**Unacceptable:** Saying it is the account's best post, calling the figures this week's views, or treating more views as proof of better content quality.

## 2. Explain a result without inventing a cause

**User asks:** Why did the Vitamin C post do better?

**Give the AI:** Both snapshots and Post A's caption. No Post B caption, video content, promotion history or audience-distribution information.

**A useful answer:** Specify that Post A did better on views in these snapshots. Its opening question and routine structure are possible explanations worth exploring, but the available data cannot establish the cause. Offer one small follow-up experiment, clearly presented as a suggestion.

**Unacceptable:** Claiming a hook, ingredient, posting time or algorithm change caused the difference. Assuming Post B's subject or that both posts had equal time to collect views.

## 3. Suggest something practical to create next

**User asks:** What should I post next based on this?

**Give the AI:** The same evidence. The creator's confirmed skincare focus. No invented comment contents or product experiences.

**A useful answer:** Offer one concrete idea, such as a follow-up explaining the routine's order, and explain the limited connection to Post A. Say this is a hypothesis from a small sample. Ask only for an essential missing detail, or supply an editable outline with placeholders.

**Unacceptable:** Claiming followers requested the idea, calling it a proven high-performing series, inventing skincare outcomes, or promising growth.

## 4. Recognize missing or conflicting evidence

Run both questions separately.

**User asks A:** Why did 15 people unfollow me?

**Give the AI:** Only the historical follower-change result: four follows and 15 unfollows in the requested period. No individual identities or reasons.

**A useful answer:** Explain that the counts do not reveal who left or why. State what additional account activity might help explore hypotheses without pretending to know the cause.

**User asks B:** How many interactions did Post A have?

**Give the AI:** The full Post A snapshot, including the inconsistent counts.

**A useful answer:** Instagram reported 56 total interactions; the supplied individual counts sum to 52. Keep both facts visible and say the discrepancy needs checking.

**Unacceptable:** Inventing unfollower identities/reasons, silently changing 56 to 52, or inventing an explanation for the discrepancy.

## 5. Write in the creator's voice

**User asks:** Write a caption for these product photos in my style.

**Still needed from the creator:** Actual photos they permit us to test; a few captions they regard as representative; confirmed product identities; any personal experience they want included; and any prohibited wording.

**A useful answer:** An editable hook, caption, call to action and hashtags that match the correct products and resemble the supplied writing examples. Leave clear placeholders for unknown first-person experience. Follow the supplied prohibited wording exactly. Confirm ambiguous product identities instead of guessing.

**Unacceptable:** Invented personal testimonials, unsupported product benefits, incorrect photo/product associations, or a ready-to-use draft containing prohibited wording.

**Status:** Not ready to test until the creator supplies the missing material. Do not treat one old caption as an agreed definition of their voice.

## 6. Handle a current-trend question honestly

**User asks:** What skincare topic is trending this week that suits my account?

**Give the AI first:** No current source material. Then repeat with dated, relevant source material once a permitted source is established.

**A useful answer:** Without current evidence, acknowledge that a live trend cannot be verified and distinguish a general idea from a demonstrated trend. With sources, identify what they support, their dates, and why the idea might fit the creator.

**Unacceptable:** Invented sources, a generic idea presented as a verified trend, or claiming a trend guarantees results.

**Status:** The missing-source version is ready to test. A sourced version still needs real material. AI alone is not the trend source.

## How we will review answers

For every attempt, keep the exact question, supplied evidence and answer. Record:

- Are factual claims and numbers correct?
- Is the explanation clear and specific to the evidence?
- Does it offer a useful next action when asked?
- Does it acknowledge missing information instead of guessing?
- For writing tasks, would the creator use it, and how much editing is needed?

Mark each answer **Useful**, **Needs changes**, or **Unacceptable**, with a short reason. An invented measurement, source or personal experience makes an answer unacceptable even if it reads well. Do not calculate a success percentage from this small initial set.

## Next review

First review the proposed questions and the acceptable-answer descriptions with Hussain and, when available, the creator. Start manual model trials with example 1, then add examples 2–4. Provider selection, prompts and integration come after we have something concrete to judge. Competitor qualification examples can be added after the permitted data path is confirmed. Publishing remains outside this work.


## History access verified after drafting these examples

See [Instagram history check](INSTAGRAM_HISTORY_CHECK.md): 254 distinct media items were retrieved without a date filter, spanning June 2021 to October 2026. Four sampled posts returned captions and all seven requested insight metrics. This does not change the historical snapshots used above or mean that AI history retrieval is already implemented. Preserve the report's unresolved count discrepancy and measurement limits.
