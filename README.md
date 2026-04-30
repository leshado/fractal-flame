# fractal-flame

CLI-проект на Go для генерации изображений **fractal flame** на основе математических функций (вариант chaos game / IFS + вариации) в PNG.

## Примеры

Ниже — несколько примеров рендеров, сгенерированных этим проектом:

<div style="text-align:center">
  <img src="assets/images/ribbon_fractal.png" alt="Fractal ribbons" />
  <img src="assets/images/sierpinski_triangle.png" alt="Sierpinski triangle" />
  <img src="assets/images/barnsley_fern.png" alt="Ribbon fractal" />
</div>

## Features

- Генерация PNG (RGB, 8 bit на канал)
- Однопоточно или многопоточно (`--threads`)
- Набор нелинейных преобразований: `linear`, `sinusoidal`, `spherical`, `swirl`, `horseshoe`
- Аффинные преобразования
- Оценка viewport по сэмплам перед основным рендером
- Прогресс в логах (период задаётся `--progress-period`)
- Симметрия (вращательные копии точки) через `--symmetry-level`
- Параметры можно задавать:
    - флагами командной строки
    - через JSON-конфиг (`--config`)
    - дефолтами

## Requirements

- Go 1.26+

## Быстрый старт

Посмотреть доступные параметры:

```bash
go run ./cmd/flame --help
```

Запуск с примером конфига:

```bash
go run ./cmd/flame --config configs/barnsley_fern.json
```

Вывод логов:

- человекочитаемый (по умолчанию):

```bash
go run ./cmd/flame --config configs/barnsley_fern.json --log-format=console
```

- JSON:

```bash
go run ./cmd/flame --config configs/barnsley_fern.json --log-format=json
```

## Параметры CLI

Основные флаги (актуальные — `--help`):

- `--config` — путь к JSON-конфигу (необязательный)
- `-w, --width` — ширина изображения
- `--height` — высота изображения
- `-i, --iteration-count` — количество итераций
- `-o, --output-path` — путь для PNG
- `-t, --threads` — количество worker’ов
- `--seed` — seed (int или float)
- `-p, --progress-period` — период логов прогресса (сек.)
- `-s, --symmetry-level` — уровень вращательной симметрии (N >= 1)
- `--background` — `black|transparent`
- `--log-format` — `console|json`

Повторяемые флаги:

- `--function name=weight` — вариации и веса (можно указывать несколько раз)
- `--affine a,b,c,d,e,f` — аффинные параметры (можно указывать несколько раз)

Приоритет параметров:

1. CLI
2. JSON (`--config`)
3. (дефолтов нет — либо задаёте параметры, либо получаете ошибку валидации)

## JSON конфиг

Пример:

```json
{
  "width": 3500,
  "height": 3500,
  "iteration_count": 100000000,
  "output_path": "ribbon_fractal.png",
  "threads": 4,
  "seed": 42,
  "symmetry_level": 3,
  "functions": [
    {
      "name": "linear",
      "weight": 0.40
    },
    {
      "name": "swirl",
      "weight": 0.35
    },
    {
      "name": "horseshoe",
      "weight": 0.15
    },
    {
      "name": "spherical",
      "weight": 0.05
    },
    {
      "name": "sinusoidal",
      "weight": 0.05
    }
  ],
  "affine_params": [
    {
      "a": 0.85,
      "b": 0.10,
      "c": 0.50,
      "d": -0.10,
      "e": 0.85,
      "f": 0.10
    },
    {
      "a": 0.30,
      "b": -0.40,
      "c": -0.20,
      "d": 0.40,
      "e": 0.30,
      "f": 0.50
    },
    {
      "a": 0.10,
      "b": 0.00,
      "c": 0.90,
      "d": 0.00,
      "e": 0.10,
      "f": -0.90
    },
    {
      "a": 0.50,
      "b": 0.80,
      "c": -0.30,
      "d": -0.80,
      "e": 0.50,
      "f": 0.20
    },
    {
      "a": -0.20,
      "b": 0.10,
      "c": 0.00,
      "d": 0.10,
      "e": 0.20,
      "f": 0.60
    },
    {
      "a": 0.95,
      "b": 0.05,
      "c": -0.10,
      "d": -0.05,
      "e": 0.95,
      "f": -0.10
    }
  ]
}
```

## Как это работает

- На каждой итерации выбирается случайное аффинное преобразование
- Точка проходит через аффинное преобразование и затем через набор нелинейных преобразований
- После часть точек попадает в гистограммный буфер: считаются попадания и накапливается цвет
- После рендера буферы воркеров мерджатся, применяется gamma и (опционально) фон