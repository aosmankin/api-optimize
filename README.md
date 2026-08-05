# apiopt

Небольшой HTTP API для экспериментов с профилированием. Сервис принимает список чисел и возвращает значения без повторов, сохраняя исходный порядок.

## Запуск

```bash
go run ./cmd/api
```

```bash
curl -X POST localhost:8080/unique \
  -H 'Content-Type: application/json' \
  -d '{"numbers":[3,1,3,2,1]}'
```

pprof доступен по адресу `http://localhost:8080/debug/pprof/`.
