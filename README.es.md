# ARA 1488 · Atlas de Mujeres en el Espacio

[English](README.md) · [Português](README.pt-BR.md) · **Español**

![ARA 1488 demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1488 logo" width="96" align="left">

**Las mujeres que abrieron la órbita — primeros vuelos y contribuciones decisivas, década a década.**

Atlas de astronautas y científicas: año del primer vuelo o de la contribución decisiva, años desde entonces, décadas y países representados. Todo se ejecuta en tu máquina: sin cuenta, sin telemetría, sin red externa, sin CDN. Tu JSON nunca sale de la computadora.

<br clear="left">

![Tarjetas-retrato en órbita — cada tarjeta en su propio anillo](assets/print.png)

## Qué hace

- Atlas cronológico con los años desde cada primer vuelo o contribución decisiva (año de referencia 2026).
- Registros por década y países representados, para ver de un vistazo cómo se amplía el acceso.
- El registro más antiguo y la década con más registros, calculados localmente desde tu lista.
- **Tarjetas-retrato en órbita — cada tarjeta en su propio anillo** — dark premium dashboard, complete interface in English (default), Portuguese and Spanish with a visible EN/PT/ES selector and the preference saved in `localStorage`.

![Gráfico generado por el propio agente](assets/grafico.svg)

## Ejemplo real (demostración determinista)

```console
$ ./bin/ara1488 demo
ARA 1488 Women in Space Atlas — demo (fixed illustrative set, 2026)
9 women · earliest: Katherine Johnson (1962) · 4 countries · busiest decade: 1960s (2)
  1962  Katherine Johnson        USA          orbital mechanics (64 years since)
  1963  Valentina Tereshkova     USSR         cosmonaut (63 years since)
  1982  Svetlana Savitskaya      USSR         cosmonaut (44 years since)
  1983  Sally Ride               USA          astronaut (43 years since)
  1992  Mae Jemison              USA          astronaut (34 years since)
  1997  Kalpana Chawla           India/USA    astronaut (29 years since)
  2012  Liu Yang                 China        taikonaut (14 years since)
  2019  Christina Koch           USA          astronaut (7 years since)
  2022  Jessica Watkins          USA          astronaut (4 years since)
```

Un arreglo de personas o `{"women":[...]}`; cada una necesita `name`, `country`, `year`, `field`.

```console
$ ./bin/ara1488 atlas exemplo/women.json
$ ./bin/ara1488 atlas exemplo/women.json --json
```

## Cómo ejecutarlo

```console
$ make check
$ ./bin/ara1488 serve   # http://127.0.0.1:14880
```

Cero dependencias (solo biblioteca estándar de Go). El servidor escucha únicamente en `127.0.0.1:14880`.

## API (solo local)

`GET /api/health` → `{"ok":true,"agente":"ara1488","porta":14880}` · `GET /api/demo` → JSON del análisis de demostración · `POST /api/atlas` con tu JSON → JSON del análisis · `GET /` → página trilingüe (inglés por defecto, selector EN/PT/ES, preferencia guardada).

## Pruebas

`make check` ejecuta la suite completa (núcleo, servidor y comprobaciones trilingües: diccionarios EN/PT/ES con claves idénticas, selector de idioma con preferencia guardada y los tres README enlazados), regenera `assets/grafico.svg` y lo compara byte a byte, y ejecuta la demostración y el archivo de ejemplo.

## Privacidad

Todo se ejecuta en tu máquina: sin cuenta, sin telemetría, sin red externa, sin CDN. Tu JSON nunca sale de la computadora.

## Límites honestos

La demostración incluida es un conjunto pequeño, fijo e ilustrativo (año de referencia 2026), no un registro completo ni oficial; las fechas y banderas están simplificadas para aprender y comparar. Verifica los detalles operativos o históricos con las agencias y fuentes primarias.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
