---
name: hunt-info-disclosure
description: "Info disclosure: API over-serialisation, cache/session leaks, CI/CD and repos, cloud storage, debug panels, GraphQL, PII, exposed files, source maps. PT: vazamento, bucket, sourcemap, PII."
---

# Information disclosure: APIs, cloud, CI/CD, source maps and PII

Disclosure pays when the leaked data is sensitive or unlocks another bug. Show the exact field, why it is private, and who it belongs to.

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
| `disclosure-metodologia-e-fuzzing.md` | Information Disclosure — Metodologia e etapa de fuzzing |
| `disclosure-api-e-json-endpoints.md` | Information Disclosure — APIs, endpoints JSON e serialização |
| `disclosure-cache-e-memoria.md` | Information Disclosure — Cache, sessão e memória |
| `disclosure-cicd-e-repositorios.md` | Information Disclosure — CI/CD, logs e repositórios |
| `disclosure-cloud-e-storage.md` | Information Disclosure — Cloud, buckets e storage |
| `disclosure-debug-e-monitoramento.md` | Information Disclosure — Debug, actuator e monitoramento |
| `disclosure-graphql.md` | Information Disclosure — GraphQL |
| `disclosure-osint-e-pii.md` | Information Disclosure — OSINT, PII e dados de terceiros |
| `disclosure-servidor-e-misconfig.md` | Information Disclosure — Servidor, misconfig e arquivos expostos |
| `disclosure-web-artefatos-e-sourcemaps.md` | Information Disclosure — Artefatos web, JS e sourcemaps |

## Boundaries

- Only test inside the task's authorized scope. Third-party intel is a lead, not a target.
- These references assume an authorized engagement; they do not grant permission.
- Prefer the smallest proof that shows impact; record request/response evidence for every claim.
