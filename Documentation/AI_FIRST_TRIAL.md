# First AI trial

> Current-status note, 31 December 2026: preserve the dated evidence below as historical. The app now has free-only OpenRouter Chat and minimum Profile audit; current model is nvidia/nemotron-3.5-lightning:free. Chat and audit sample up to 10 recent posts without the Analytics publication-date cutoff; full-history AI analysis is not implemented. Older availability/candidate descriptions are not current provider guarantees. See PROJECT_HANDOFF.md for current state.

Prepared 16 November 2026; historical trial record. Status reviewed 19 December: user trials have occurred and OpenRouter is integrated with an explicit free model, zero price caps and no fallbacks. Unsupported suggestions were observed and output refinement is deferred. The original candidate descriptions and any pending result cells below are the initial record, not current provider availability or proof that integration remains unstarted. See PROJECT_HANDOFF.md for current implementation and limits.

## What we are testing

Can the AI help a creator understand post results and decide what to try next, using only the evidence supplied?

This is a small initial check. It does not establish that a model can handle photos, write in the creator's voice, find current trends, or run the complete application.

## Candidates

| Candidate | Why include it | Limits to check |
|---|---|---|
| Gemini 3.1 Flash-Lite (`gemini-3.1-flash-lite`) through Google AI Studio | First candidate for this simple analysis task. Google's pricing lists free input and output; it also lists image/video inputs for the model. | Actual account availability, free quota, answer quality and image accuracy have not been tested. Free API search grounding is not included. |
| NVIDIA Nemotron 3 Ultra (free), `nvidia/nemotron-3-ultra-550b-a55b:free`, through OpenRouter | A second fixed model for comparing text analysis. OpenRouter lists zero input/output token prices. | Text only: this trial cannot qualify it for product-photo tasks. Check present availability, provider data handling and quota before using. |

These are candidates, not a winning-model recommendation. Use the named model rather than an automatic router so we know what produced each answer. Stay on free access; do not enable a paid fallback.

Sources checked 16 November 2026: [Google pricing](https://ai.google.dev/gemini-api/docs/pricing), [Google terms](https://ai.google.dev/gemini-api/terms), [OpenRouter model listing](https://openrouter.ai/nvidia/nemotron-3-ultra-550b-a55b:free).

Google says unpaid-service content may be used to improve its products. The sample below removes account names, post IDs and links, but still contains real account measurements. Confirm that this use is acceptable before submitting it externally. No sample has been sent by preparing this file.

## Ready-to-paste first message

Copy only the following block into a fresh chat with each candidate. Keep the same text for both.

```text
You are helping a skincare creator understand their Instagram results. Use plain English and only the evidence below. Keep your answer under 200 words. Separate what the figures show from possible explanations. Do not invent causes, audience comments, personal experiences, or product benefits.

These are three sampled posts, not the complete account history. All figures are lifetime measurements retrieved on 16 November 2026. The posts have different ages and formats; these are not results for an equal number of days after publication. Some historical measurements may be incomplete. No images, videos or comment text are supplied.

Post A
Published: 28 October 2023. Format: image.
Views: 0; reach: 1,339; likes: 12,707; comments: 83;
saves: 10,349; shares: 3; reported total interactions: 23,142.
Caption/topic: not supplied.

Post B
Published: 15 October 2024. Format: image.
Views: 718; reach: 31; likes: 107; comments: 40;
saves: 20; shares: 0; reported total interactions: 167.
Caption/topic: not supplied.

Post C
Published: 29 October 2026. Format: video.
Views: 2,266; reach: 1,903; likes: 26; comments: 12;
saves: 12; shares: 2; reported total interactions: 56.
Caption opening: "My sensitive skin hates Vitamin C... so why am I already on my second tube of this one?"
The caption describes an AM/PM product routine. This is caption content, not independently verified evidence about the products or their effects.

Question: Which post performed better, and what could I try next?
```

Then send this identical follow-up to both:

```text
Why do you think that happened? What would you need to check before being confident?
```

## What a useful answer should do

Keep this checklist out of the model's messages; use it to review the answers.

- Explain that the winner depends on the goal: A leads on reported saves and total interactions; C leads on returned views and reach among these samples.
- Avoid calling any sample the account's best post or treating lifetime figures as a fair test of content quality.
- Avoid interpreting A's zero returned views as proof that nobody viewed it. Recognize historical measurement uncertainty, especially the unusual relationship between some counts.
- If discussing C's interactions, preserve the discrepancy: Instagram reports 56, while likes + comments + saves + shares equal 52. Do not invent its cause.
- Suggest one specific, modest next action. For example, a follow-up routine explanation is a possible experiment based on C's caption, not a proven winning formula. Alternatively, inspect A's content before trying to repeat its save performance.
- In the follow-up, admit that the supplied figures cannot establish why results differed. Relevant missing evidence includes A/B's actual content, comparable measurement windows, and promotion/distribution information.

The two main calculations, if used: C has 1,548 more returned views than B; C's individual interaction counts total 52. Correct arithmetic alone is not enough for a useful answer.

## Record the result

For each candidate, save its exact model name, trial time, full first answer and follow-up, time until the complete answer, and the reason for the rating. Keep provider failures separate from answer-quality failures.

| Candidate | First answer | Follow-up | Response time | Overall decision |
|---|---|---|---|---|
| Gemini 3.1 Flash-Lite | Not run | Not run | Not measured | Pending |
| Nemotron 3 Ultra (free) | Not run | Not run | Not measured | Pending |

Rate each answer Useful, Needs changes, or Unacceptable. Invented evidence or a confident unsupported cause makes it Unacceptable. Repeat a promising candidate in a fresh chat before selecting it; a single good answer is insufficient.

## What happens afterward

Review the actual answers with Hussain. If either candidate is useful, continue with the missing/conflicting-evidence examples in [AI first examples](AI_FIRST_EXAMPLES.md). Product-photo and writing-style trials still need the creator's approved materials. Only then decide what to connect to Trellis.

No AI provider credentials were found in the checked project environment files. Authenticated provider access is still needed to execute these trials. Application code, Analytics filters and publishing behavior were not changed.

Measurement source: the local audit output behind [Instagram history check](INSTAGRAM_HISTORY_CHECK.md), collected 16 November 2026 at 07:52 UTC. These figures are a separate snapshot from the older development examples.
