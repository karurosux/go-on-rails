---
name: gor-ste-doc
description: Explain any topic (an application, a system, a process, a machine) in ASD-STE100 Simplified Technical English and publish it as an interactive spec-sheet HTML artifact with diagrams. Use whenever the user asks for an explanation in STE, Simplified Technical English, ASD-STE100, "controlled English", or wants a technical-manual-style page that explains something in simple, unambiguous language — even if they only say "explain this simply like an aviation manual" or "make an STE page about X". Also the STE writing-rules reference other gor skills apply to project documents (plan files, the feature map).
---

# STE Doc

Produce a technical-manual explanation of a topic in ASD-STE100 (Simplified Technical English), rendered as a spec-sheet HTML artifact with figures and, when the topic has a rule system, one interactive model.

## STE for gor project documents

When another gor skill sends you here for a markdown document that lives in
the repo — a plan file in `docs/prompts/`, `docs/feature-map.md`, a README
section — apply only the "STE writing rules" section below. Skip the
artifact workflow, the document structure, and the figures: those are for
published spec-sheet pages, not working documents.

## Workflow

1. **Gather the facts.** Read the code/docs if the topic is a project, or ask/research otherwise. Collect: what the thing is, who uses it, the main procedure, the rules/calculations it applies, its outputs, and its limits. Never invent numbers.
2. **Write the STE text** (rules below). Draft every sentence in STE before thinking about layout.
3. **Structure the document** (template below).
4. **Add figures** for the mechanisms the prose cannot show cheaply. Add **one interactive model** only when the topic has a rule system worth exploring (a calculation, thresholds, a state machine).
5. **End with the project dictionary** — this is what makes the Technical Names compliant.
6. **Publish as an artifact.** Follow the artifact page contract (theme tokens, phone width, etc.). Use `assets/example.html` as the styling and figure reference — reuse its token system, section pattern, and figure pattern rather than redesigning from scratch, but re-skin the accent if the subject calls for it.

## STE writing rules

STE exists so that a reader with limited English, or a translator, cannot misread a sentence. Every rule serves that: one word, one meaning, one thought per sentence.

**Sentences**
- Descriptive sentences: 25 words maximum. Procedural (instruction) sentences: 20 words maximum.
- One instruction per sentence. Instructions use the imperative: "Remove the cover." — never "The cover should be removed."
- One topic per paragraph; 6 sentences maximum per paragraph.
- Active voice. The agent is explicit: "The application calculates the grade", not "the grade is calculated".
- Simple tenses only (past, present, future). No -ing forms as verbs, no perfect tenses, no conditionals like "would".

**Vocabulary**
- Use a word in one meaning only, and prefer the approved STE general words. Common swaps: commence→start, approximately→about, utilize→use, verify→make sure, require→need (as "X is necessary"), perform→do, obtain→get, adjacent→near, sufficient→enough, prior to→before.
- Words NOT approved that drafts often slip in: automatically (rewrite: "The application calculates X. A person does not do the calculation."), evidence ("The photographs show the condition"), ensure (use "make sure"), via, enable, allow (use "can" or "lets"), appropriate, relevant.
- Always use articles: "the technician", "a report" — never "Technician makes report".
- Noun clusters of 3 words maximum. Break "device inspection report cap" into "the limit on the reports of an inspection".

**Technical Names and Technical Verbs**
- Domain terms outside the approved dictionary (IMEI, PDF, API, grade, checklist…) are legal as **Technical Names / Technical Verbs** *when the project defines them*. Collect every such term as you write, and define each in the final dictionary section. This is how the document reaches full compliance without losing its domain vocabulary — do not paraphrase domain terms into vagueness.

**Tone check before shipping:** read each sentence as a non-native speaker would. If two readings exist, rewrite.

## Document structure

Use this exact section skeleton (renumber as needed; omit sections the topic lacks):

1. **Description** — what the thing is, in 2–4 sentences. If it produces a graded/classified output, show the categories as chips.
2. **The users** — who operates it, in role terms.
3. **The procedure** — numbered steps (the `ol.proc` pattern), one instruction or fact per step. Follow with a flow figure if the procedure has states or a gate.
4. **The rules / the calculation** — the rule system in STE prose, then a to-scale static figure (weights, thresholds) and the interactive model if warranted.
5. **The output** — what the thing produces and who can see it. A boundary diagram fits here when access control is part of the story.
6. **The limits** — quantitative limits as a table with `tabular-nums`.
7. **The project dictionary** — a table: Term | Category (Technical Name / Technical Verb) | Definition. Definitions are themselves STE sentences.

Header: document title, subtitle in STE, and a mono meta row (`Spec ASD-STE100` · issue date). Do not include compliance percentages or compliance claims unless the user asks.

**Figure captions are STE too**: "Figure 1 — The inspection flow. The flow goes in one direction only." Caption states the figure's one claim.

## Figures

- Draw the mechanism, not labeled boxes: the path, the gate, the boundary, the one-way arrow. If a sentence says it faster, write the sentence.
- Hand-authored inline SVG, sized by `viewBox`, scaled with CSS, `currentColor` for strokes/text so both themes work, one literal hue (the accent) for the element that carries the point. Arrowheads via `<defs><marker>`. Labels 9–12px, short. Wrap in `<figure>` with the `<svg>` carrying `role="img"` and an `aria-label`, plus a `<figcaption>`.
- Wide figures get a `min-width` on the SVG inside an `overflow-x: auto` wrapper so phones scroll the figure, not the page.
- **The interactive model**: controls (sliders, a number input, a toggle) → a live result (big output value, a "which rule fired" line, a stacked bar of contributions). Implement the real rules in plain JS, no libraries. If you simplified thresholds, the caption must say "This model shows the rules. It is not the production engine." Give every control a stable `id` and a `<label>`.

## Worked example

`assets/example.html` is a complete instance (the GradeLab device-grading app): header, all seven sections, a flow figure, a to-scale weight bar, an interactive grade calculator, a boundary diagram, and the project dictionary. Read it before building your first page in a session — copy its CSS token structure and figure mechanics, replace all content with the new topic's.
