---
name: hunt-open-redirect
description: "Open redirect: detection, allowlist/parser bypass, path normalisation, Host header, deeplinks, OAuth redirect_uri, token-leak and ATO chains. PT: open redirect, allowlist, redirect_uri."
---

# Open redirect: allowlist bypass, host header, OAuth and deeplinks

A redirect alone is low severity; its value is the chain. Prove the token or credential that leaks through it.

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
| `redir-deteccao-e-contexto.md` | Open Redirect — Detecção, canário e mapa de contexto |
| `redir-bypass-allowlist.md` | Open Redirect — Bypass de allowlist e parsing de URL |
| `redir-host-header.md` | Open Redirect — Host header e X-Forwarded-Host |
| `redir-impacto-e-encadeamento.md` | Open Redirect — Impacto, encadeamento e falsos "sem impacto |
| `redir-oauth-e-sso.md` | Open Redirect — OAuth, OIDC e SSO (redirect_uri) |
| `redir-path-e-normalizacao.md` | Open Redirect — Path traversal, normalização e bugs de concatenação |
| `redir-payloads-e-execucao.md` | Open Redirect — Payloads base e prova de execução |
| `redir-protocolos-e-deeplinks.md` | Open Redirect — Protocolos customizados, deeplinks e clientes móveis |

## Boundaries

- Only test inside the task's authorized scope. Third-party intel is a lead, not a target.
- These references assume an authorized engagement; they do not grant permission.
- Prefer the smallest proof that shows impact; record request/response evidence for every claim.
