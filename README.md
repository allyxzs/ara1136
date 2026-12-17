# ARA 1136 — Vision Guide

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1136 logo" width="120">

> Plain language for your eyes — and a clear sense of when a symptom cannot wait.

ARA 1136 is a local, private, educational guide about vision (ARA 11xx family — people, care & well-being). It explains common terms in simple words — myopia, hyperopia, astigmatism, presbyopia, dry eye, the 20-20-20 rule and warning signs — and maps reported symptoms to an urgency level with reasons and next steps. The interface is a modern dark-amber Snellen chart: shrinking letter rows you can tap, a symptom checklist, and a translated urgency banner. Everything runs on your machine, in English, Portuguese or Spanish, with no cloud and no telemetry.

> ⚠️ **Health disclaimer:** this is an educational guide. It does **not** diagnose, prescribe, or replace an ophthalmologist or optometrist. Sudden vision symptoms — sudden loss, a curtain or shadow, new double vision — need **urgent care immediately**. Do not wait for an app.

## What it does

- **Symptom urgency guidance** from 10 symptom codes plus duration in days, always escalating when in doubt:
  - `emergency` — sudden vision loss, curtain/shadow, new double vision → care now;
  - `urgent_soon` — new flashes/floaters, eye pain, light sensitivity, red eye with pain or light sensitivity, blur that appeared in the last couple of days → same day;
  - `book_exam` — gradual blur, persistent red eye, mild symptoms over a month → book an eye exam;
  - `self_care_routine` — dryness or screen headache alone → rest, 20-20-20, routine exam.
- **Reasons and next steps** as translatable codes, rendered in EN/PT/ES.
- **Plain-language topic cards**: myopia, hyperopia, astigmatism, presbyopia, dry eye, the 20-20-20 rule, warning signs.
- **Interactive Snellen chart** (illustration only — screen size and distance mean it is not a vision test).

## Demo

Deterministic, offline, fixed date (2026-12-17). New flashes/floaters plus recent blur escalate to same-day urgent care:

```console
$ ./bin/ara1136 demo
ARA 1136 — Vision Guide (2026-12-17)
symptoms: flashes_floaters, gradual_blur · duration_days: 2
urgency: urgent_soon (Urgent — same day)
Why this level:
  - New flashes or a shower of floaters need a same-day eye exam.
  - Blur that appeared in the last couple of days is treated as urgent here.
Next steps:
  - Contact an eye clinic or urgent care today.
  - Avoid rubbing the eye and skip contact lenses until seen.
  - Bring your glasses and a list of medicines you use.
  - If it worsens or new symptoms appear, seek care sooner.
Topics in plain language: Myopia (nearsightedness) · Hyperopia (farsightedness) · Astigmatism · Presbyopia · Warning signs
Honest limits: this is an educational guide. It does not diagnose, prescribe, or replace an ophthalmologist or optometrist. Sudden vision symptoms need urgent care immediately — do not wait for an app.
```

![screenshot](assets/print.png)

![urgency ladder chart](assets/grafico.svg)

## How to run

Requires Go 1.22+ (standard library only, zero dependencies). The launcher in `bin/` compiles on first use.

```sh
./bin/ara1136 demo                      # deterministic demo (--lang en|pt|es)
./bin/ara1136 guide exemplo/sintomas.json
./bin/ara1136 grafico assets/grafico.svg
./bin/ara1136 serve                     # http://127.0.0.1:11360
./bin/ara1136 --version
make check                              # vet + tests + chart diff + demo + example
```

Input JSON (`exemplo/sintomas.json`):

```json
{ "symptoms": ["gradual_blur", "dryness"], "duration_days": 90 }
```

Symptom codes: `sudden_loss`, `curtain`, `double_vision`, `flashes_floaters`, `eye_pain`, `redness`, `light_sensitivity`, `gradual_blur`, `dryness`, `screen_headache`. `duration_days: 0` means "started today or unsure" and escalates blur instead of reassuring.

## API

Local only, bound to `127.0.0.1:11360`:

| Endpoint | Description |
|---|---|
| `GET /` | Trilingual web page (EN default, PT, ES; preference in localStorage) |
| `GET /api/health` | `{"ok":true,"agente":"ara1136","porta":11360}` |
| `GET /api/demo` | Fixed demo result as JSON |
| `POST /api/guide` | Body `{"symptoms":[...],"duration_days":N}` → urgency, reason codes, next-step codes, topic codes |

## Tests

```sh
make test    # go vet + go test ./... -count=1
make check   # tests + deterministic chart diff + demo + example guide
```

Tests cover the urgency rules (emergency, same-day, book-exam, self-care, persistence and recent-blur escalation), validation and deduplication, chart determinism, the HTTP API, and the trilingual contract: the page carries EN/PT/ES dictionaries with identical key sets plus a visible selector, and the three READMEs exist and link each other.

## Privacy

Local and private by design: the server binds only to `127.0.0.1:11360`, there is no external network, no CDN, no account and no telemetry. Your symptoms never leave your machine.

## Honest limits

- Educational only: no diagnosis, no prescription, no substitute for an ophthalmologist or optometrist.
- The rules are deliberately conservative — when in doubt they escalate — but they cannot see your eye, your history or your medicines.
- The Snellen chart is an illustration, not a vision test.
- If symptoms are sudden or worsening, seek urgent care immediately instead of using this tool.

## License

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
