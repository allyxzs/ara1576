<p align="center"><img src="assets/demo.gif" alt="ARA 1576 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1576 logo" width="120"></p>

# ARA 1576 — Accessibility Audit Planner

**Sube la rampa antes de llamarlo accesible — puntúa cada barrera.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1576/actions/workflows/ci.yml/badge.svg)

> ⚖️ Solo información general y planificación — no es asesoramiento legal. Las reglas varían según el lugar y cambian con el tiempo; verifica con organismos oficiales y busca un abogado calificado o la defensoría pública para tu caso.

## Qué hace

Puntúa una auditoría de accesibilidad de un edificio o sitio web: cada ítem (pasa / parcial / falla / no aplica) se pondera por gravedad, generando un porcentaje general, los fallos críticos y una lista de correcciones prioritarias ordenada por gravedad.

- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demostración determinista sin conexión, gráfico SVG del propio código
- Solo biblioteca estándar, cero dependencias, escucha solo en 127.0.0.1

## Interfaz

![ARA 1576](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Go, standard library only.

```bash
./bin/ara1576 demo
./bin/ara1576 audit exemplo/audit.json
./bin/ara1576 grafico assets/grafico.svg
./bin/ara1576 serve   # http://127.0.0.1:15760
make check
```

## Demostración determinista (datos ficticios, fecha de referencia 2026-12-18)

```text
ARA 1576 — Accessibility Audit Planner (demo, 2026-12-18)
Community Library (fictional): score 57.4% (15.5/27 weighted points)
pass 3 · partial 2 · fail 2 · n/a 1 · critical failures 1
Priority: Ramp slope and handrails (partial, severity 5)
```

## Entrada de ejemplo

[`exemplo/audit.json`](exemplo/audit.json) — fictional, fixed data, fully offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1576","porta":15760}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/audit` | main analysis (JSON body like the example) |

## Pruebas

```bash
make check
```

## Privacidad

Todo corre en tu máquina. Sin red externa, sin CDN, sin telemetría, sin cuenta. Tu entrada nunca sale de 127.0.0.1.

## Límites honestos

Las estimaciones y listas son ayudas de planificación basadas solo en los números que escribes; no leen contratos, recibos ni registros oficiales y no pueden confirmar lo que decidirá una empresa, un tribunal o un organismo. Solo información general y planificación — no es asesoramiento legal. Las reglas varían según el lugar y cambian con el tiempo; verifica con organismos oficiales y busca un abogado calificado o la defensoría pública para tu caso.

MIT — Copyright (c) 2026 allyxzs
