---
name: hunt-xss
description: "XSS: contexts, tag/filter bypass, attribute/URL and JS strings, CSP bypass/gadgets, DOM postMessage and prototype pollution, renderers, uploads, blind OOB, exfiltration. PT: XSS, CSP bypass, DOM XSS."
---

# XSS: context, filter/CSP bypass, DOM, blind and exfiltration

XSS is proven by script execution in a real browser session, then by the impact it enables (session theft, CSRF, action as the victim).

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
| `xss-deteccao-e-contexto.md` | XSS — Detecção, canário e mapa de contexto |
| `xss-atributos-e-urls.md` | XSS — Contexto de atributo e de URL |
| `xss-blind-oob.md` | XSS — Blind XSS e confirmação out-of-band |
| `xss-bypass-encoding-js.md` | XSS — Bypass de encoding em strings JavaScript |
| `xss-bypass-tags-e-filtros.md` | XSS — Bypass de filtros de tag (substituição e custom tags) |
| `xss-cookies-refletidos.md` | XSS — Cookies refletidos e cookie smuggling |
| `xss-csp-bypass.md` | XSS — Bypass de CSP |
| `xss-csp-form-action.md` | XSS — Bypass de CSP via form-action ausente |
| `xss-csp-gadgets.md` | XSS — Gadgets para bypass de CSP |
| `xss-dangling-markup-e-base.md` | XSS — Dangling markup e injeção na tag base |
| `xss-exfiltracao-e-impacto.md` | XSS — Exfiltração e impacto (cookies, CSRF, sessão) |
| `xss-import-uuid-cache.md` | XSS — Importação, UUID e cache de HTML |
| `xss-ofuscacao-e-schemes.md` | XSS — Ofuscação de payload e esquemas perigosos |
| `xss-payloads-e-execucao.md` | XSS — Payloads de execução e provas mínimas |
| `xss-postmessage-dom.md` | XSS — DOM XSS via postMessage |
| `xss-prototype-pollution.md` | XSS — Prototype pollution para DOM XSS |
| `xss-renderizadores-texto.md` | XSS — Renderizadores de texto (Markdown, BBCode, rich-text) |
| `xss-upload-e-filename.md` | XSS — Uploads, nome de arquivo e sniffing |

## Boundaries

- Only test inside the task's authorized scope. Third-party intel is a lead, not a target.
- These references assume an authorized engagement; they do not grant permission.
- Prefer the smallest proof that shows impact; record request/response evidence for every claim.
