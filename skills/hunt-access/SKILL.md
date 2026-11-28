---
name: hunt-access
description: "Access control: BOLA/IDOR objects, BFLA functions, RBAC escalation, tenant crossing, SSO/JWT/session, reset and WebSocket edge. Prove an identity beyond its role. PT: BOLA, BFLA, escalonamento."
---

# Access control: BOLA, BFLA, RBAC and tenant boundaries

Broken access control is proven when an identity performs an action its role does not allow. A 403 that turns into 200 is not enough: show what the forbidden action produced.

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
| `access-deteccao-e-metodologia.md` | Access Control — Detecção, dois atores e mapa de papéis |
| `access-bfla-funcoes-e-endpoints.md` | Access Control — BFLA (função/endpoint privilegiado) |
| `access-bola-e-idor-objeto.md` | Access Control — BOLA / IDOR de objeto e dado privado |
| `access-email-verification-e-sso.md` | Access Control — Bypass de verificação de e-mail e SSO |
| `access-escalacao-de-privilegios-rbac.md` | Access Control — Escalação de privilégios em RBAC |
| `access-mobile-e-componentes-exportados.md` | Access Control — Mobile, componentes exportados e deep links |
| `access-multi-tenant-e-organizacao.md` | Access Control — Multi-tenant, organização e convites |
| `access-oauth-e-sso-flows.md` | Access Control — OAuth, SSO e troca de código/token |
| `access-password-reset-e-recuperacao.md` | Access Control — Reset de senha e recuperação de conta |
| `access-provisioning-saml-e-tokens-de-app.md` | Access Control — Provisionamento, SAML e tokens de app |
| `access-token-jwt-e-sessao.md` | Access Control — Token, JWT e sessão |
| `access-triagem-e-impacto.md` | Access Control — Triagem, impacto e disciplina de PoC |
| `access-websocket-e-bypass-de-controles.md` | Access Control — WebSocket, Origin e bypass de controles de borda |

## Boundaries

- Only test inside the task's authorized scope. Third-party intel is a lead, not a target.
- These references assume an authorized engagement; they do not grant permission.
- Prefer the smallest proof that shows impact; record request/response evidence for every claim.
