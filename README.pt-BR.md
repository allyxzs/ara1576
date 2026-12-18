<p align="center"><img src="assets/demo.gif" alt="ARA 1576 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1576 logo" width="120"></p>

# ARA 1576 — Accessibility Audit Planner

**Suba a rampa antes de chamar de acessível — pontue cada barreira.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1576/actions/workflows/ci.yml/badge.svg)

> ⚖️ Informação geral e planejamento apenas — não é aconselhamento jurídico. As regras variam por local e mudam com o tempo; verifique junto a órgãos oficiais e procure um advogado qualificado ou a defensoria pública para o seu caso.

## O que faz

Pontua uma auditoria de acessibilidade de prédio ou site: cada item da lista (passa / parcial / falha / não se aplica) é ponderado pela gravidade, gerando um percentual geral, as falhas críticas e uma lista de correções prioritárias ordenada por gravidade.

- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demonstração determinística offline, gráfico SVG do próprio código
- Só biblioteca padrão, zero dependências, escuta só em 127.0.0.1

## Interface

![ARA 1576](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Go, standard library only.

```bash
./bin/ara1576 demo
./bin/ara1576 audit exemplo/audit.json
./bin/ara1576 grafico assets/grafico.svg
./bin/ara1576 serve   # http://127.0.0.1:15760
make check
```

## Demonstração determinística (dados fictícios, data de referência 2026-12-18)

```text
ARA 1576 — Accessibility Audit Planner (demo, 2026-12-18)
Community Library (fictional): score 57.4% (15.5/27 weighted points)
pass 3 · partial 2 · fail 2 · n/a 1 · critical failures 1
Priority: Ramp slope and handrails (partial, severity 5)
```

## Entrada de exemplo

[`exemplo/audit.json`](exemplo/audit.json) — fictional, fixed data, fully offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1576","porta":15760}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/audit` | main analysis (JSON body like the example) |

## Testes

```bash
make check
```

## Privacidade

Tudo roda na sua máquina. Sem rede externa, sem CDN, sem telemetria, sem conta. Sua entrada nunca sai de 127.0.0.1.

## Limites honestos

Estimativas e listas são ajudas de planejamento baseadas só nos números que você digita; não leem contratos, recibos ou registros oficiais e não podem confirmar o que uma empresa, tribunal ou órgão decidirá. Informação geral e planejamento apenas — não é aconselhamento jurídico. As regras variam por local e mudam com o tempo; verifique junto a órgãos oficiais e procure um advogado qualificado ou a defensoria pública para o seu caso.

MIT — Copyright (c) 2026 allyxzs
