---
name: hunt-misconfig
description: "Misconfig: CORS, cache poisoning/deception, clickjacking, CMS, actuator/debug, email verification, open GraphQL, headers/DNS, exposed panels, subdomain takeover. PT: misconfig, CORS, takeover."
---

# Misconfiguration: CORS, cache, clickjacking, GraphQL, takeover

Misconfiguration findings need a demonstrated consequence, not just a missing header. Chain to data access, token theft or code execution.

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
| `misconfig-deteccao-e-metodologia.md` | Misconfig — Detecção, mapa de superfície e triagem |
| `misconfig-actuator-e-debug-endpoints.md` | Misconfig — Actuator, debug e endpoints de diagnóstico |
| `misconfig-cache-poisoning-e-deception.md` | Misconfig — Cache poisoning e cache deception |
| `misconfig-clickjacking-e-ui-redressing.md` | Misconfig — Clickjacking e UI redressing |
| `misconfig-cms-e-wordpress.md` | Misconfig — CMS e WordPress (instalação exposta, traversal) |
| `misconfig-cors.md` | Misconfig — CORS mal configurado |
| `misconfig-email-e-verificacao.md` | Misconfig — Bypass de verificação de e-mail |
| `misconfig-graphql-e-api-aberta.md` | Misconfig — GraphQL introspecção e API sem autenticação |
| `misconfig-headers-e-transporte.md` | Misconfig — Headers, DNS e transporte (SPF/DMARC/TRACE/HSTS) |
| `misconfig-info-disclosure-e-paineis.md` | Misconfig — Exposição de painéis, serviços internos e logging |
| `misconfig-postmessage-e-token-leak.md` | Misconfig — postMessage e vazamento de token |
| `misconfig-subdomain-takeover.md` | Misconfig — Subdomain takeover (CNAME órfão) |
| `misconfig-triagem-e-impacto.md` | Misconfig — Triagem, impacto e disciplina de report |

## Boundaries

- Only test inside the task's authorized scope. Third-party intel is a lead, not a target.
- These references assume an authorized engagement; they do not grant permission.
- Prefer the smallest proof that shows impact; record request/response evidence for every claim.
