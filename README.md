# apiopt

Небольшой API для экспериментов с `pprof`, benchmark и trace. Сервис принимает список чисел и возвращает уникальные значения, сохраняя порядок.

## Запуск

```bash
go run ./cmd/api
```

Пример запроса:

```bash
curl -X POST localhost:8080/unique \
  -H 'Content-Type: application/json' \
  -d '{"numbers":[3,1,3,2,1]}'
```

Ответ:

```json
{"numbers":[3,1,2],"count":3}
```

## Нагрузка и профилирование

Нагрузчик запускается отдельно:

```bash
go run ./cmd/load -workers 8 -duration 20s
```

Во время нагрузки можно снять профиль или trace:

```bash
go tool pprof 'http://localhost:8080/debug/pprof/profile?seconds=20'
go tool pprof http://localhost:8080/debug/pprof/heap
curl -o trace.out 'http://localhost:8080/debug/pprof/trace?seconds=5'
go tool trace trace.out
```

Benchmark:

```bash
go test ./internal/api -bench BenchmarkUniqueNumbers -benchmem
```

В истории есть теги `before-optimization` и `after-optimization`. Сначала дубли искались вложенным циклом, затем поиск был заменён на `map[int]struct{}`. На моей машине новый вариант работал примерно в два раза быстрее, но использовал больше памяти на операцию. Для этого примера я оставил вариант с `map`, потому что под нагрузкой основным узким местом был CPU.

Проверка проекта:

```bash
go test ./...
go vet ./...
```
