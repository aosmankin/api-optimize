# apiopt

Небольшой учебный API, на котором я пробовал `pprof`, benchmark и trace.
Сервис принимает массив чисел и возвращает его без повторов, сохраняя порядок.

Запуск:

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

Для нагрузки есть отдельная команда:

```bash
go run ./cmd/load -workers 8 -duration 20s
```

Пока она работает, можно снять профиль или trace:

```bash
go tool pprof 'http://localhost:8080/debug/pprof/profile?seconds=20'
go tool pprof http://localhost:8080/debug/pprof/heap
curl -o trace.out 'http://localhost:8080/debug/pprof/trace?seconds=5'
go tool trace trace.out
```

Benchmark запускается так:

```bash
go test ./internal/api -bench BenchmarkUniqueNumbers -benchmem
```

Изначально повторы искались вложенным циклом. После профилирования я заменил этот участок на `map[int]struct{}`. По CPU стало заметно лучше, хотя памяти новый вариант использует больше. Старую и новую версии можно посмотреть по тегам `before-optimization` и `after-optimization`.

Тесты:

```bash
go test ./...
```
