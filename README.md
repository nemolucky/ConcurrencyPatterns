# Concurrency Patterns in Go

Учебный репозиторий с примерами конкурентности на Go и мини-проектом, который объединяет несколько паттернов в одном конвейере.

## Примеры

| Паттерн | Что показывает |
| --- | --- |
| [Generator](patterns/generator) | Возвращает канал и выдаёт значения по одному. |
| [Pipeline](patterns/pipeline) | Соединяет этапы обработки через каналы. |
| [Fan-Out](patterns/fanOut) и [Fan-In](patterns/fanIn) | Распределяют задачи между обработчиками и собирают результаты в один поток. |
| [Worker Pool](patterns/workerPool) | Обрабатывает очередь фиксированным числом воркеров. |
| [Bounded Concurrency](patterns/boundedConcurrency) | Ограничивает число активных задач семафором. |
| [Cooperative Cancellation](patterns/cooperativeCancellation) | Останавливает работу по сигналу от `context.Context`. |
| [Dynamic Select](patterns/dynamicSelect) | Отключает ветку `select` присваиванием `nil` каналу. |
| [Task Group](patterns/errgroup) | Ждёт завершения группы задач и передаёт первую ошибку через `errgroup`. |
| [Singleflight](patterns/singleflyght) | Объединяет одновременные запросы к репозиторию по одному ключу. |
| [Mutex-Protected State](patterns/mutex) и [State Ownership](patterns/state-ownership) | Обновляют общий счётчик под мьютексом или через одну горутину, которая владеет данными. |

Для запуска нужен Go 1.27. Из корня репозитория:

```bash
go run ./patterns/generator
```

## Мини-проект

[Word Count in Folder](wordCountInFolder/README.md) рекурсивно находит `.txt`-файлы, считает слова в пуле воркеров и собирает итог. При ошибке или Ctrl+C конвейер отменяется через общий контекст.

```bash
go run ./wordCountInFolder/cmd -dir ./testdata/wordcount -workers 4
go test -race ./wordCountInFolder/...
```

На тестовом наборе ожидается `TOTAL: 12`.
