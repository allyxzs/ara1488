# ARA 1488 · Atlas de Mulheres no Espaço

[English](README.md) · **Português** · [Español](README.es.md)

![ARA 1488 demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1488 logo" width="96" align="left">

**As mulheres que abriram a órbita — primeiros voos e contribuições decisivas, década a década.**

Atlas de astronautas e cientistas: ano do primeiro voo ou da contribuição decisiva, anos desde então, décadas e países representados. Tudo roda na sua máquina: sem conta, sem telemetria, sem rede externa, sem CDN. Seu JSON nunca sai do computador.

<br clear="left">

![Cartões-retrato em órbita — cada cartão no seu anel](assets/print.png)

## O que faz

- Atlas cronológico com os anos desde cada primeiro voo ou contribuição decisiva (ano de referência 2026).
- Registros por década e países representados, para ver de relance o acesso se alargando.
- O registro mais antigo e a década com mais registros, calculados localmente da sua lista.
- **Cartões-retrato em órbita — cada cartão no seu anel** — dark premium dashboard, complete interface in English (default), Portuguese and Spanish with a visible EN/PT/ES selector and the preference saved in `localStorage`.

![Gráfico gerado pelo próprio agente](assets/grafico.svg)

## Exemplo real (demonstração determinística)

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

Um array de pessoas ou `{"women":[...]}`; cada uma precisa de `name`, `country`, `year`, `field`.

```console
$ ./bin/ara1488 atlas exemplo/women.json
$ ./bin/ara1488 atlas exemplo/women.json --json
```

## Como rodar

```console
$ make check
$ ./bin/ara1488 serve   # http://127.0.0.1:14880
```

Zero dependências (só biblioteca padrão de Go). O servidor escuta apenas em `127.0.0.1:14880`.

## API (só local)

`GET /api/health` → `{"ok":true,"agente":"ara1488","porta":14880}` · `GET /api/demo` → JSON da análise de demonstração · `POST /api/atlas` com seu JSON → JSON da análise · `GET /` → página trilíngue (inglês padrão, seletor EN/PT/ES, preferência salva).

## Testes

`make check` roda a suíte completa (núcleo, servidor e checagens trilíngues: dicionários EN/PT/ES com chaves idênticas, seletor de idioma com preferência salva e os três READMEs linkados), regenera `assets/grafico.svg` e compara byte a byte, e roda a demonstração e o arquivo de exemplo.

## Privacidade

Tudo roda na sua máquina: sem conta, sem telemetria, sem rede externa, sem CDN. Seu JSON nunca sai do computador.

## Limites honestos

A demonstração incluída é um conjunto pequeno, fixo e ilustrativo (ano de referência 2026), não um registro completo ou oficial; datas e bandeiras são simplificadas para aprendizado e comparação. Confira detalhes operacionais ou históricos com as agências e fontes primárias.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
