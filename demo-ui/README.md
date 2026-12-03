# Tender Core Demo UI

Отдельный демонстрационный интерфейс. Он не содержит бизнес-логики, API-ключей или базы данных.
Все данные запрашиваются у уже запущенного `tender-core`.

## Запуск

Сначала запустите основной проект:

```bash
cd /Users/vasilek/Desktop/Work_Leans/Tender_Core
make up
```

Затем интерфейс:

```bash
cd /Users/vasilek/Desktop/Work_Leans/Tender_Core/demo-ui
make up
make open
```

Интерфейс откроется по адресу <http://localhost:8082>.

## Остановка

```bash
cd /Users/vasilek/Desktop/Work_Leans/Tender_Core/demo-ui
make down
```

## Полное удаление

Сначала выполните `make down`, затем удалите папку `demo-ui`. Другие файлы проекта не зависят от неё.
