<p align="center"><img src="assets/demo.gif" alt="Demo de ARA 1472" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo de ARA 1472" width="120"></p>

# ARA 1472 — Observador de Estrellas Variables

**Un cuaderno de observación de curvas de luz: amplitud, plegado en fase y estimación de período desde tu registro de magnitudes — solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1472/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1472 guarda un registro de observación de una estrella variable (nombre, período conocido opcional y observaciones como fecha juliana + magnitud) y calcula:

- Magnitud media, más brillante y más débil, amplitud pico a pico y desviación estándar (recuerda: la magnitud va al revés — más brillante es menor)
- Clasificación de variabilidad por amplitud: estable / baja / moderada / alta
- Curva de luz plegada en fase con el período conocido o con el estimado
- Estimación de período Lomb–Scargle simplificada (búsqueda en rejilla de frecuencias) cuando no se da ningún período
- Interfaz de cuaderno pautado oscuro (ámbar `#fde68a`) con la curva por tiempo o por fase, más brillante arriba
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

## Interfaz

![ARA 1472](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo la biblioteca estándar de Go.

```bash
./bin/ara1472 demo
./bin/ara1472 observe exemplo/observacoes.json
./bin/ara1472 grafico assets/grafico.svg
./bin/ara1472 serve   # http://127.0.0.1:14720
make check
```

La CLI acepta `--lang en|pt|es` en el título de demo/observe.

## Demo determinista

Estrella sintética ficticia (curva sinusoidal, período real 4,2 d, época fija, fecha de referencia 2026-12-18), totalmente sin conexión:

```text
ARA 1472 — Variable Star Observer (demo, 2026-12-18)
Demo Cepheid D-1472 (fictional) · 48 observations over 17.39 d (JD 2461000.500 .. 2461017.890)
mean 8.410 mag · brightest 7.924 · faintest 8.878 · amplitude 0.954 mag · stddev 0.314
period 4.1904 d (estimated) · estimated 4.1904 d · classification moderate_amplitude
```

La estimación recupera el período sintético de 4,2 d solo desde el registro.

## Ejemplo de entrada

Ver [`exemplo/observacoes.json`](exemplo/observacoes.json) — datos ficticios y fijos:

```json
{"star": "Example variable EX-1472 (fictional)", "period_days": 5.366,
 "observations": [{"jd": 2461000.5, "magnitude": 9.1}, {"jd": 2461000.91, "magnitude": 9.37}]}
```

`period_days` es opcional; sin él, la estimación Lomb–Scargle se usa para el plegado en fase. Mínimo 3 observaciones.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1472","porta":14720}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/observe` | cuerpo = JSON del registro, devuelve el análisis |

Servidor solo en `127.0.0.1:14720`.

## Pruebas

```bash
make check   # go vet + go test + diff del grafico + demo + observe en el ejemplo
```

Las pruebas cubren estadísticas, clasificación, plegado en fase, recuperación de período, validación, la API y la regla trilingüe (claves idénticas en los diccionarios EN/PT/ES; los tres README existen y se enlazan).

## Privacidad

Local-first: sin llamadas de red, sin telemetría, sin CDN. Tu registro de observación nunca sale de tu máquina.

## Límites honestos

Cuaderno local para las observaciones que aportas. La estimación de período es una búsqueda en rejilla Lomb–Scargle simplificada y puede tener alias (sobre todo con muestreo nocturno regular); la clasificación es solo por amplitud y no identifica el tipo de variable. Confirma períodos y tipos en catálogos como VSX/AAVSO antes de publicar o reportar.

## Licencia

MIT © 2026 allyxzs — ver [LICENSE](LICENSE).
