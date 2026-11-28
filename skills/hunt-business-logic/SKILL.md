---
name: hunt-business-logic
description: "Business logic: price/quantity tampering, coupons, credit/wallet, subscription, quotas, approval steps, payment trust, race conditions. PT: lógica de negócio, cupom, preço, saldo."
---

# Business logic: price, quantity, coupons, credit, race conditions

Business logic is proven by a measured impact: a changed total, a duplicated credit, an entitlement obtained without paying. Log the numeric delta.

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
| `business-deteccao-e-metodologia.md` | Business Logic — Detecção, modelo de negócio e atores |
| `business-assinatura-e-trial.md` | Business Logic — Assinatura, plano e trial |
| `business-credito-e-saldo.md` | Business Logic — Crédito, saldo, wallet e payout |
| `business-cripto-e-web3.md` | Business Logic — Cripto, Web3 e contratos |
| `business-cupom-e-desconto.md` | Business Logic — Cupom, desconto e reuso |
| `business-limites-e-quotas.md` | Business Logic — Limites, quotas e contadores |
| `business-pagamento-e-terceiros.md` | Business Logic — Pagamento, gateway e terceiros |
| `business-preco-e-quantidade.md` | Business Logic — Preço, quantidade e total |
| `business-race-condition.md` | Business Logic — Race condition e TOCTOU |
| `business-referral-e-programas.md` | Business Logic — Referral, convites e programas de recompensa |
| `business-triagem-e-impacto.md` | Business Logic — Triagem, impacto financeiro e disciplina de PoC |
| `business-verificacao-e-etapas.md` | Business Logic — Verificação, etapas e aprovação |

## Boundaries

- Only test inside the task's authorized scope. Third-party intel is a lead, not a target.
- These references assume an authorized engagement; they do not grant permission.
- Prefer the smallest proof that shows impact; record request/response evidence for every claim.
