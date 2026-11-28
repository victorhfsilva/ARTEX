---
name: hunt-idor
description: "IDOR: identifier enumeration, two-actor detection, bypass, cross-tenant and vertical escalation, writes, GraphQL node, PII, unauthenticated objects, IDOR-to-ATO. PT: IDOR, BOLA, enumeração."
---

# IDOR: identifiers, cross-tenant, writes, GraphQL and ATO

An IDOR is proven when actor A receives or changes actor B's object. Keep both sessions and diff the response bodies.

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
| `idor-deteccao-e-metodologia.md` | IDOR — Detecção, dois atores e mapa de objetos |
| `idor-account-takeover.md` | IDOR → Account Takeover |
| `idor-bypass-e-falsos-positivos.md` | IDOR — Bypass de controles e falsos positivos |
| `idor-cross-tenant-e-admin.md` | IDOR cross-tenant e escalonamento vertical |
| `idor-escrita-e-exclusao.md` | IDOR — Escrita, exclusão e ações destrutivas |
| `idor-graphql-e-node.md` | IDOR em GraphQL — node(), GID, mutations e batch |
| `idor-ia-e-conversas.md` | IDOR em IA, conversas e chatbots |
| `idor-identificadores-e-enumeracao.md` | IDOR — Tipos de identificador e enumeração |
| `idor-import-export-e-relacoes.md` | IDOR em import/export e reatribuição de relações |
| `idor-pii-e-exposicao-de-dados.md` | IDOR de PII e exposição de dados |
| `idor-preco-e-logica-de-negocio.md` | IDOR de preço e lógica de negócio |
| `idor-unauthenticated-e-arquivos.md` | IDOR não autenticado e acesso a arquivos/anexos |

## Boundaries

- Only test inside the task's authorized scope. Third-party intel is a lead, not a target.
- These references assume an authorized engagement; they do not grant permission.
- Prefer the smallest proof that shows impact; record request/response evidence for every claim.
