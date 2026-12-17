# ARA 1136 — Guía de Visión

[English](README.md) · [Português](README.pt-BR.md) · **Español**

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="logo ARA 1136" width="120">

> Lenguaje simple para tus ojos — y claridad sobre cuándo un síntoma no puede esperar.

ARA 1136 es una guía educativa, local y privada sobre visión (familia ARA 11xx — personas, cuidado y bienestar). Explica términos comunes en palabras simples — miopía, hipermetropía, astigmatismo, presbicia, ojo seco, la regla 20-20-20 y señales de alerta — y mapea síntomas informados a un nivel de urgencia con motivos y próximos pasos. La interfaz es una tabla de Snellen moderna en ámbar oscuro: filas de letras decrecientes que puedes tocar, lista de síntomas y banner de urgencia traducido. Todo corre en tu máquina, en inglés, portugués o español, sin nube y sin telemetría.

> ⚠️ **Aviso de salud:** esto es una guía educativa. **No** diagnostica, no prescribe y no sustituye a un oftalmólogo u optometrista. Los síntomas súbitos de visión — pérdida súbita, cortina o sombra, visión doble nueva — necesitan **atención urgente inmediata**. No esperes a una aplicación.

## Qué hace

- **Orientación de urgencia por síntomas** desde 10 códigos de síntomas más duración en días, siempre escalando ante la duda:
  - `emergency` — pérdida súbita de visión, cortina/sombra, visión doble nueva → atención ahora;
  - `urgent_soon` — destellos/moscas volantes nuevas, dolor ocular, sensibilidad a la luz, ojo rojo con dolor o sensibilidad a la luz, visión borrosa surgida en los últimos dos días → el mismo día;
  - `book_exam` — visión borrosa gradual, ojo rojo persistente, síntomas leves por más de un mes → reservar examen de la vista;
  - `self_care_routine` — sequedad o dolor de cabeza por pantallas aislados → descanso, 20-20-20, examen de rutina.
- **Motivos y próximos pasos** como códigos traducibles, mostrados en EN/PT/ES.
- **Tarjetas de temas en lenguaje simple**: miopía, hipermetropía, astigmatismo, presbicia, ojo seco, la regla 20-20-20, señales de alerta.
- **Tabla de Snellen interactiva** (solo ilustración — el tamaño de pantalla y la distancia hacen que no sea una prueba de visión).

## Demo

Determinista, sin conexión, fecha fija (2026-12-17). Destellos/moscas volantes nuevas más visión borrosa reciente escalan a atención urgente el mismo día:

```console
$ ./bin/ara1136 demo --lang es
ARA 1136 — Guía de Visión (2026-12-17)
sintomas: flashes_floaters, gradual_blur · duracion_dias: 2
urgencia: urgent_soon (Urgente — el mismo día)
Por qué este nivel:
  - Destellos nuevos o lluvia de moscas volantes piden examen ocular el mismo día.
  - La visión borrosa surgida en los últimos dos días se trata como urgente aquí.
Próximos pasos:
  - Busca clínica ocular o urgencias hoy.
  - Evita frotarte el ojo y suspende lentes de contacto hasta ser atendido.
  - Lleva tus gafas y una lista de medicamentos que usas.
  - Si empeora o aparecen síntomas nuevos, busca atención antes.
Temas en lenguaje simple: Miopía · Hipermetropía · Astigmatismo · Presbicia · Señales de alerta
Límites honestos: esto es una guía educativa. No diagnostica, no prescribe y no sustituye a un oftalmólogo u optometrista. Los síntomas súbitos de visión necesitan atención urgente inmediata — no esperes a una aplicación.
```

![captura](assets/print.png)

![gráfico de la escalera de urgencia](assets/grafico.svg)

## Cómo ejecutar

Requiere Go 1.22+ (solo biblioteca estándar, cero dependencias). El lanzador en `bin/` compila en el primer uso.

```sh
./bin/ara1136 demo                      # demo determinista (--lang en|pt|es)
./bin/ara1136 guide exemplo/sintomas.json
./bin/ara1136 grafico assets/grafico.svg
./bin/ara1136 serve                     # http://127.0.0.1:11360
./bin/ara1136 --version
make check                              # vet + pruebas + diff del gráfico + demo + ejemplo
```

JSON de entrada (`exemplo/sintomas.json`):

```json
{ "symptoms": ["gradual_blur", "dryness"], "duration_days": 90 }
```

Códigos de síntomas: `sudden_loss`, `curtain`, `double_vision`, `flashes_floaters`, `eye_pain`, `redness`, `light_sensitivity`, `gradual_blur`, `dryness`, `screen_headache`. `duration_days: 0` significa "empezó hoy o no sabes" y escala la visión borrosa en vez de tranquilizar.

## API

Solo local, en `127.0.0.1:11360`:

| Endpoint | Descripción |
|---|---|
| `GET /` | Página web trilingüe (EN por defecto, PT, ES; preferencia en localStorage) |
| `GET /api/health` | `{"ok":true,"agente":"ara1136","porta":11360}` |
| `GET /api/demo` | Resultado fijo de la demo en JSON |
| `POST /api/guide` | Cuerpo `{"symptoms":[...],"duration_days":N}` → urgencia, códigos de motivos, próximos pasos y temas |

## Pruebas

```sh
make test    # go vet + go test ./... -count=1
make check   # pruebas + diff del gráfico determinista + demo + guía en el ejemplo
```

Las pruebas cubren las reglas de urgencia (emergencia, mismo día, reservar examen, autocuidado, escalada por persistencia y visión borrosa reciente), validación y deduplicación, determinismo del gráfico, la API HTTP y el contrato trilingüe: la página lleva diccionarios EN/PT/ES con conjuntos de claves idénticos y selector visible, y los tres READMEs existen y se enlazan.

## Privacidad

Local y privado por diseño: el servidor escucha solo en `127.0.0.1:11360`, sin red externa, sin CDN, sin cuenta y sin telemetría. Tus síntomas nunca salen de tu máquina.

## Límites honestos

- Solo educativo: sin diagnóstico, sin prescripción, sin sustituir a un oftalmólogo u optometrista.
- Las reglas son deliberadamente conservadoras — ante la duda, escalan — pero no ven tu ojo, tu historial ni tus medicamentos.
- La tabla de Snellen es ilustración, no prueba de visión.
- Si los síntomas son súbitos o empeoran, busca atención urgente de inmediato en vez de usar esta herramienta.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
