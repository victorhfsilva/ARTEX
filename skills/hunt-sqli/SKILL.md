---
name: hunt-sqli
description: "SQLi: error/union, blind boolean and time-based, OOB, second order, ORM, headers/cookies, GraphQL/NoSQL, stacked to RCE, WAF bypass. PT: SQLi, injeção SQL, blind, union, WAF."
---

# SQL injection: error/union, blind, second-order, WAF bypass

Prove injection with a reproducible payload and extracted data. Time-based results need repetition; prefer OOB or a data proof over timing alone.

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
| `sqli-deteccao-e-contexto.md` | SQLi — Detecção, contexto e prova de injeção |
| `sqli-blind-boolean-e-time.md` | SQLi — Blind (boolean e time-based) e OOB |
| `sqli-error-e-union.md` | SQLi — Error-based e Union-based |
| `sqli-graphql-e-nosql.md` | SQLi — GraphQL, NoSQL e motores de busca |
| `sqli-header-e-cookie.md` | SQLi — Headers, cookies e pontos não-óbvios |
| `sqli-segunda-ordem-e-orm.md` | SQLi — Segunda ordem, ORM e parâmetros internos |
| `sqli-stacked-e-rce.md` | SQLi — Stacked queries, escrita de arquivo e RCE |
| `sqli-triage-e-impacto.md` | SQLi — Triagem, impacto e disciplina de PoC |
| `sqli-waf-e-bypass.md` | SQLi — WAF e bypass de filtros |

## Boundaries

- Only test inside the task's authorized scope. Third-party intel is a lead, not a target.
- These references assume an authorized engagement; they do not grant permission.
- Prefer the smallest proof that shows impact; record request/response evidence for every claim.
