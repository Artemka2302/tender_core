# Tender Core

Go-сервис для получения закупок из Контур.Закупок, выборочной передачи вложений в отдельный Tender Document Parser и извлечения бизнес-данных из готового текста.

LLM не используется. Распознавание документов остаётся в отдельном Python-микросервисе. Go-сервис отвечает за оркестрацию и извлечение данных:

```text
Контур.Закупки → данные API → отбор нужных документов → Tender Document Parser → Markdown каждого файла → Go Extractor
```

Extractor внутри сервиса собирает:

- товарные позиции;
- количество и единицы измерения;
- цена за единицу и сумма, если они указаны;
- бюджет заказчика;
- адрес и срок поставки;
- условия оплаты.

### Как выбираются документы

Сервис не отправляет в parser все вложения подряд. Сначала он использует структурированные позиции, цены и адрес поставки из карточки Контур.Закупок. Затем выбирает только недостающие источники:

- ТЗ, техническую часть и спецификацию — для состава и количества;
- НМЦК/НМЦД, смету и расчёт цены — для опубликованных цен;
- проект договора — для места, срока поставки и оплаты.

Общие условия, инструкции, формы заявок, приказы, стандарты, чертежи, визуализации, сертификаты и протоколы пропускаются. Каждый распознанный файл обрабатывается отдельно: договор не может породить товарные позиции, а таблицы характеристик не считаются перечнем материалов. Технические сведения об обработке документов в публичный ответ не включаются.

Фильтрация на `qualified/rejected` временно отключена: обрабатываются все закупки, которые вернул поиск.

### Формат результата

Публичный ответ не содержит технических статусов скачивания, заданий parser-сервиса, внутренних предупреждений и источников. Пакетный метод возвращает только общее количество найденных закупок и готовые данные тендеров:

```json
{
  "total_found": 100,
  "tenders": [
    {
      "id": "IS123",
      "name": "Поставка строительных материалов",
      "url": "https://zakupki.kontur.ru/IS123",
      "budget": {"amount": 500000, "currency": "RUB"},
      "lots": [
        {
          "number": 1,
          "name": "Фанера",
          "materials": [
            {
              "name": "Фанера ФСФ 2440x1220x18 мм",
              "category": "plywood",
              "document_position_number": 13,
              "specification": {
                "mark": "ФСФ",
                "grade": "2/2",
                "wood_species": "Берёза",
                "standard": "ГОСТ 3916.1-2018",
                "thickness": "18 мм",
                "format": "2440x1220 мм",
                "dimensions": ["2440x1220x18 мм"],
                "characteristics": [
                  {"name": "Толщина", "values": [{"value": "18", "unit": "мм"}]}
                ]
              },
              "quantity": {"value": 25, "unit": "sheet", "raw_unit": "лист"},
              "physical": {
                "weight_per_unit": {"value": "32", "unit": "кг"}
              },
              "packaging": {
                "type": "паллета",
                "units_per_pallet": "40 листов"
              },
              "published_price": {
                "unit_price": 2300,
                "total_price": 57500,
                "currency": "RUB",
                "vat": "20%",
                "date": "2026-12-01",
                "source": "Коммерческое предложение №15",
                "supplier": "ООО Склад",
                "warehouse_address": "г. Москва, ул. Складская, 1",
                "minimum_order": "20 листов",
                "availability": "350 листов"
              }
            }
          ],
          "logistics": {
            "delivery_points": [
              {
                "customer": "Заказчик",
                "address": "г. Москва",
                "position_numbers": [13],
                "materials": [
                  {"document_position_number": 13, "name": "Фанера ФСФ 2440x1220x18 мм"}
                ],
                "instructions": "Точное время согласовать с заказчиком",
                "contract_start_date": "2026-12-10",
                "contract_end_date": "2027-01-20"
              }
            ],
            "shipping_address": "г. Химки, Складская улица, 1",
            "delivery_term": "В течение 10 рабочих дней",
            "delivery_schedule": "Двумя отдельными партиями",
            "total_weight": "12 тонн",
            "vehicle_type": "Тентованный грузовой автомобиль",
            "trip_count": "2 рейса",
            "loading_terms": "Силами поставщика",
            "unloading_terms": "Силами поставщика",
            "transport_terms": "Транспортом поставщика",
            "quality_documents": "Передать сертификаты соответствия и паспорта качества",
            "production_requirements": "Товар должен быть произведён не ранее сентября 2026 года",
            "manipulator_required": true,
            "permit_required": true,
            "time_restrictions": "Рабочие дни с 09:00 до 16:00"
          },
          "economics": {
            "payment": {
              "terms": "Оплата после приёмки",
              "advance_payment_percent": 10,
              "deferral": "30 календарных дней"
            },
            "securities": {
              "application": {"amount": 5000},
              "contract": {"percent": 5}
            },
            "published_costs": {
              "logistics": "50 000 рублей, включая НДС"
            },
            "warranty_terms": "12 месяцев со дня приёмки"
          }
        }
      ]
    }
  ]
}
```

## Запуск

Один раз подготовить настройки:

```bash
cp .env.example .env
```

После этого открыть `.env` и заполнить `KONTUR_API_KEY`.

Запустить весь комплект одной командой:

```bash
make up
```

Остановить весь комплект:

```bash
make down
```

Дополнительные команды:

```bash
make status   # состояние контейнеров
make logs     # последние логи Go и parser
make restart  # полностью перезапустить
```

`make up` запускает Redis, parser API, parser worker и Go API в Docker. Go API будет доступен на `http://localhost:8081`, parser API — на `http://localhost:8080`.

Для разработки Go-кода без контейнера extractor можно использовать `make dev`: parser запускается в Docker, а Go API — в текущем терминале. Остановка Go в таком режиме выполняется `Ctrl+C`, затем `make parser-down`.

## Запрос

```bash
curl -X POST http://localhost:8081/v1/extractions \
  -H 'Content-Type: application/json' \
  -d '{
    "tender_id": "396-018",
    "text": "Фанера ФСФ — 25 листов. Место поставки: г. Саратов"
  }'
```

## Проверка

```bash
make check
```

## API

- `POST /v1/extractions` — извлечь данные из текста;
- `POST /v1/tenders/search` — выполнить поиск в Контур.Закупках;
- `POST /v1/tenders/search-and-extract` — найти первые N закупок и полностью обработать их;
- `GET /v1/tenders/{purchase_id}` — получить полную карточку закупки;
- `POST /v1/tenders/{purchase_id}/extract` — скачать документы, разобрать их parser-сервисом и извлечь данные;
- `GET /health/live` — проверка процесса;
- `GET /health/ready` — проверка готовности.

### Поиск

Тело запроса передаётся в Контур.Закупки без изменения:

```bash
curl -X POST http://localhost:8081/v1/tenders/search \
  -H 'Content-Type: application/json' \
  -d '{
    "Text": ["фанера"],
    "DateTimeFrom": "2026-11-01T00:00:00+03:00",
    "DateTimeTo": "2026-12-01T23:59:59+03:00",
    "Attachments": true,
    "PageNumber": 1
  }'
```

### Полный проход по одной закупке

```bash
curl -X POST http://localhost:8081/v1/tenders/IS89298804/extract
```

Ответ содержит краткие данные закупки, число найденных и выбранных документов, статусы скачивания и пропуска, результат parser-сервиса и структурированное извлечение из Markdown отдельных документов.

### Поиск и обработка нескольких закупок

```bash
curl -X POST http://localhost:8081/v1/tenders/search-and-extract \
  -H 'Content-Type: application/json' \
  -d '{
    "limit": 1,
    "filters": {
      "Text": ["фанера"],
      "DateTimeFrom": "2026-11-01T00:00:00+03:00",
      "DateTimeTo": "2026-12-31T23:59:59+03:00",
      "Attachments": true,
      "PageNumber": 1
    }
  }'
```

Синхронный пакет ограничен десятью закупками. Готовые запросы для VS Code находятся в [`tender_core.http`](./tender_core.http).
# tender_core
