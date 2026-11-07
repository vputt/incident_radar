# Incident Radar

CLI-утилита для потокового чтения NGINX-логов из локального файла, набора файлов по glob-маске или HTTP/HTTPS URL

Описание задания находится в [TASK.md](TASK.md)

## Текущее состояние

Реализован MR1:

- разбор и валидация аргументов командной строки
- чтение локальных файлов `.log` и `.txt`
- раскрытие glob-маски и последовательное чтение найденных файлов
- чтение HTTP/HTTPS URL
- единый интерфейс источников
- потоковая построчная обработка без загрузки всего источника в память
- список имен обработанных источников для будущего отчета
- exit code `2` для ошибок аргументов и ожидаемых ошибок источника

На текущем этапе строки только читаются

Параметр `--output` уже обязателен и проверяется, но файл отчета еще не создается

## Архитектура

| Пакет | Ответственность |
|---|---|
| `internal/config` | Разбор флагов и проверка конфигурации |
| `internal/source` | Локальные и HTTP-источники, раскрытие glob-маски |
| `internal/stream` | Построчное чтение `io.Reader` |
| `internal/app` | Последовательная обработка источников и сбор списка `files` |
| `cmd/incident-radar` | Запуск приложения, HTTP-клиент и exit codes |

Локальный файл и HTTP body представлены одним интерфейсом `Source`. Приложение открывает и закрывает по одному источнику за раз. Обработка выполняется последовательно, горутины в MR1 не используются

`bufio.Scanner` начинает с буфера 64 КБ и допускает строку размером до 1 МБ. HTTP-клиент имеет общий timeout 30 секунд

## Параметры

| Параметр | Назначение |
|---|---|
| `--path`, `-p` | Локальный файл, glob-маска или HTTP/HTTPS URL |
| `--format`, `-f` | Формат будущего отчета: `json` или `markdown` |
| `--output`, `-o` | Путь будущего отчета |
| `--from` | Начальная дата в формате `YYYY-MM-DD` |
| `--to` | Конечная дата в формате `YYYY-MM-DD` |

Формат по умолчанию: `json`

Для `json` output должен иметь расширение `.json`, для `markdown` расширение `.md`. Если указаны обе даты, должно выполняться `from < to`

## Запуск

Локальный файл:

```powershell
go run ./cmd/incident-radar --path sample_logs/access.txt --format json --output report.json
```

Glob-маска:

```powershell
go run ./cmd/incident-radar --path "sample_logs/*.txt" --format markdown --output report.md
```

URL можно проверить через тестовый сервер. В первом терминале:

```powershell
go run ./cmd/log-server --port 8000
```

Во втором терминале:

```powershell
go run ./cmd/incident-radar --path http://127.0.0.1:8000/access.txt --format json --output report.json
```

Успешный запуск MR1 завершается без вывода в консоль. Указанный output-файл пока не создается

Те же команды можно запускать через Makefile:

```powershell
make run ARGS="--path sample_logs/access.txt --format json --output report.json"
make serve
```

## Exit codes

| Код | Значение |
|---:|---|
| `0` | Источники успешно прочитаны |
| `1` | Непредвиденная внутренняя ошибка |
| `2` | Некорректные аргументы или ожидаемая ошибка источника |

## Проверка проекта

```powershell
go tool golangci-lint fmt --diff
go tool golangci-lint run
go test ./...
go test -race ./...
```

Или через Makefile:

```powershell
make format
make check
make test
make test-race
make build
```
