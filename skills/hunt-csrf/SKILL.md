---
name: hunt-csrf
description: "CSRF: state-changing actions, token bypass, Origin/Referer, SameSite, JSON/API and method tricks, OAuth/login CSRF, WebSocket, cache chains. PT: CSRF, SameSite, Origin, token."
---

# CSRF: token bypass, SameSite, JSON/API and OAuth

CSRF is proven in a browser: the victim's session performs the action without their intent. Pair it with an ATO or money-movement chain to raise severity.

This skill is a router over a curated pt-BR reference library. Each reference is a
self-contained playbook with payloads, gates and false-positive discipline. The
reference bodies are written in Portuguese (pt-BR): read them as-is.

## How to use

1. Read the detection/methodology reference first — it defines actors, the map of
   the surface, and what counts as proof for this class.
2. Pick the reference that matches the boundary or sink you are testing from the
   table below.
3. Read it before probing: `cat ${SKILL_DIR}/references/<file>`
4. Every finding still goes through `triage-validation` (7-question gate) and
   `evidence-hygiene` before it is reported.

## Reference map

| Reference | Covers |
| --- | --- |
| `csrf-metodologia-e-deteccao.md` | CSRF — Metodologia, detecção e fuzzing de ações de estado |
| `csrf-cache-e-encadeamento.md` | CSRF — Cache, vazamento de token e encadeamento de impacto |
| `csrf-json-e-api.md` | CSRF — JSON, Content-Type, métodos e APIs |
| `csrf-oauth-e-sso.md` | CSRF — OAuth, SSO, login CSRF e account linking |
| `csrf-origin-e-referer.md` | CSRF — Origin, Referer e validação de origem |
| `csrf-samesite-e-cookies.md` | CSRF — SameSite, cookies e smuggling de cookie |
| `csrf-token-e-bypass.md` | CSRF — Tokens: falhas de validação e bypass |
| `csrf-websocket-e-mobile.md` | CSRF — WebSocket, deeplinks e clientes móveis |

## Boundaries

- Only test inside the task's authorized scope. Third-party intel is a lead, not a target.
- These references assume an authorized engagement; they do not grant permission.
- Prefer the smallest proof that shows impact; record request/response evidence for every claim.
