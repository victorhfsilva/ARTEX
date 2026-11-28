---
name: hunt-auth
description: "Auth: login bypass, exposed creds, session/cookie takeover, OTP/2FA, password reset, brute force, OAuth/SSO trust, JWT claims, token leak. PT: autenticação, bypass, 2FA, JWT, reset."
---

# Authentication: login bypass, session, OTP/2FA, reset and JWT

Authentication flaws are proven by reaching an authenticated state as someone you are not. Capture the before/after identity in the evidence.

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
| `auth-deteccao-e-metodologia.md` | Auth — Detecção, mapa de fluxo e atores |
| `auth-ato-por-sessao-e-cookie.md` | Auth — ATO por sessão e cookie |
| `auth-bypass-de-login-e-client-side.md` | Auth — Bypass de login e manipulação client-side |
| `auth-credenciais-expostas-e-hardcoded.md` | Auth — Credenciais e tokens expostos / hardcoded |
| `auth-oauth-e-sso-trust.md` | Auth — OAuth, SSO e confiança no provedor |
| `auth-open-redirect-e-token-leak-para-ato.md` | Auth — Open redirect e vazamento de token para ATO |
| `auth-otp-e-2fa-bypass.md` | Auth — OTP e bypass de 2FA |
| `auth-password-reset-e-recuperacao.md` | Auth — Reset de senha e recuperação de conta |
| `auth-rate-limit-e-bruteforce.md` | Auth — Rate limit e brute force de autenticação |
| `auth-subdomain-takeover-e-cookie-scope.md` | Auth — Subdomain takeover como bypass de autenticação |
| `auth-token-jwt-e-claims.md` | Auth — Token, JWT e validação de claims |
| `auth-triagem-e-impacto.md` | Auth — Triagem, impacto e disciplina de PoC |

## Boundaries

- Only test inside the task's authorized scope. Third-party intel is a lead, not a target.
- These references assume an authorized engagement; they do not grant permission.
- Prefer the smallest proof that shows impact; record request/response evidence for every claim.
