# apiopt

Небольшой HTTP-сервис для экспериментов с `pprof`, benchmark и trace. Endpoint принимает список чисел и возвращает уникальные значения в исходном порядке.

## Запуск

```bash
go run ./cmd/api
```

Проверка:

```bash
curl -X POST localhost:8080/unique \
  -H 'Content-Type: application/json' \
  -d '{"numbers":[3,1,3,2,1]}'
```

Ответ:

```json
{"numbers":[3,1,2],"count":3}
```

## Нагрузка и профили

В отдельном терминале:

```bash
go run ./cmd/load -workers 8 -duration 20s
```

CPU profile:

```bash
go tool pprof http://localhost:8080/debug/pprof/profile?seconds=20
```

Heap profile:

```bash
go tool pprof http://localhost:8080/debug/pprof/heap
```

Trace:

```bash
curl -o trace.out 'http://localhost:8080/debug/pprof/trace?seconds=5'
go tool trace trace.out
```

## Benchmark

```bash
go test ./internal/api -bench BenchmarkUniqueNumbers -benchmem
```

В репозитории оставлены теги `before-optimization` и `after-optimization`. На моей машине получилось примерно так:

```text
before: 1.19 ms/op, 209 KB/op, 69 allocs/op
after:  0.50 ms/op, 332 KB/op, 55 allocs/op
```

Главная проблема была в поиске дублей обычным вложенным циклом. После замены на `map[int]struct{}` обработка стала примерно в 2.4 раза быстрее. Число аллокаций уменьшилось, но общий объём памяти на операцию вырос из-за хеш-таблицы. Для этого задания я оставил такой компромисс: под нагрузкой CPU оказался важнее.

## Проверка проекта

```bash
go test ./...
go vet ./...
```
