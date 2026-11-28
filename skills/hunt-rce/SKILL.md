---
name: hunt-rce
description: "RCE: command/argument injection, SSTI, deserialization, upload to webshell, image processing, JNDI/Log4Shell, DevOps panels, supply chain, SQLi/SSRF chains. PT: RCE, injeção de comando, SSTI."
---

# RCE: command/argument injection, SSTI, deserialization, upload

RCE is proven by executing a harmless canary and showing its output. Prefer id/echo over destructive commands and never leave a live shell behind.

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
| `rce-deteccao-e-metodologia.md` | RCE — Detecção, canário e mapa de sink |
| `rce-argument-injection.md` | RCE — Injeção de argumento de linha de comando |
| `rce-command-injection.md` | RCE — Injeção de comando de SO |
| `rce-deserialization.md` | RCE — Desserialização insegura |
| `rce-devops-e-middleware.md` | RCE — DevOps, middleware e painéis expostos |
| `rce-file-upload-webshell.md` | RCE — Upload de arquivo e webshell |
| `rce-image-e-media-processing.md` | RCE — Processamento de imagem e mídia |
| `rce-jndi-e-log4shell.md` | RCE — JNDI e Log4Shell |
| `rce-sqli-traversal-e-ssrf-to-rce.md` | RCE — Cadeias a partir de SQLi, traversal e SSRF |
| `rce-ssti.md` | RCE — Server-Side Template Injection (SSTI) |
| `rce-supply-chain-e-cicd.md` | RCE — Supply chain e CI/CD |
| `rce-triagem-e-impacto.md` | RCE — Triagem, impacto e disciplina de PoC |

## Boundaries

- Only test inside the task's authorized scope. Third-party intel is a lead, not a target.
- These references assume an authorized engagement; they do not grant permission.
- Prefer the smallest proof that shows impact; record request/response evidence for every claim.
