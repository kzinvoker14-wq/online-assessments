# Online Assessment API

Билет №4. Серверная часть сервиса онлайн-экзаменов: преподаватель составляет тест из вопросов с вариантами ответа и публикует его, студент проходит попытку с ограничением по времени, сервер сам проверяет ответы и считает баллы.

Курс CSE 5032 «Разработка веб-сервисов», Satbayev University.

## Участники

| Участник | Роль |
| --- | --- |
| Волков Илья Павлович | схема БД и миграции, репозитории, сервисы, HTTP-слой, тесты, документация |

## Для кого и какую задачу решает

Преподавателю нужно провести тест у группы так, чтобы время у всех было одинаковым, правильные ответы не утекли к студентам, а результаты собрались в одну ведомость без ручной проверки. Сервис отвечает за эти три вещи: дедлайн считает сервер, студент получает вопросы без признака правильного ответа, проверка идёт автоматически при завершении попытки.

## Сценарии

Преподаватель:
1. Регистрируется и входит, получает JWT.
2. Создаёт экзамен (название, длительность в минутах, число попыток).
3. Добавляет, изменяет и удаляет вопросы. Тип вопроса `single` (один правильный вариант) или `multiple` (несколько).
4. Публикует экзамен. Пустой экзамен опубликовать нельзя, опубликованный нельзя менять.
5. Смотрит ведомость результатов.

Студент:
1. Видит только опубликованные экзамены.
2. Начинает попытку, получает вопросы и время окончания.
3. Сохраняет ответы по одному вопросу, ответ можно перезаписать до дедлайна.
4. Завершает попытку и получает балл. После дедлайна ответы не принимаются, попытка закрывается сама.

## Почему Go

- Модули 12-14 курса мы делали на Go (net/http, PostgreSQL, JWT), стек знакомый.
- Маршрутизатор стандартной библиотеки с Go 1.22 понимает `GET /api/exams/{id}`, отдельный фреймворк не нужен. Внешних зависимостей две: драйвер PostgreSQL `lib/pq` и `golang-jwt`.
- `context.Context` проходит через все слои до запроса к БД: если клиент оборвал соединение, запрос к базе отменяется.
- Сборка даёт один бинарник, миграции встроены в него через `embed`.

Ограничение выбора: `lib/pq` находится в режиме поддержки, новые проекты чаще берут `pgx`. Мы оставили `database/sql`, потому что интерфейс стандартный и замена драйвера затрагивает только `cmd/api/main.go` и `repository/postgres/db.go`.

## Архитектура

```
HTTP-запрос
  -> middleware: recover, логирование, проверка JWT и роли
  -> handler   (internal/handler)   разбор JSON и path-параметров, DTO, коды ответа
  -> service   (internal/service)   правила: владелец, публикация, лимит попыток, дедлайн, проверка ответов
  -> repository (internal/repository)        интерфейсы
       -> postgres (internal/repository/postgres)  SQL, транзакции
  -> PostgreSQL
```

- В обработчиках нет SQL. Обработчик знает только интерфейсы сервисов, сервис знает только интерфейсы репозиториев.
- Зависимости собираются в одном месте, `cmd/api/main.go`, и передаются через конструкторы.
- Сущности БД лежат в `internal/domain`, модели запросов и ответов в `internal/dto`. Студент получает `AttemptQuestion` без поля `isCorrect`, преподаватель получает `QuestionResponse` с ним.
- Ошибки: сервисы возвращают доменные ошибки (`ErrNotFound`, `ErrForbidden`, `ValidationError`, `RuleError`), функция `writeError` в `internal/handler/respond.go` единственная переводит их в HTTP-коды. Формат всех ошибок одинаковый:

```json
{"error": {"code": "validation_failed", "message": "некорректные данные запроса",
           "fields": {"durationMinutes": "от 1 до 600 минут"}}}
```

## База данных

Схема создаётся миграцией `migrations/0001_init.sql` при старте сервиса. Применённые версии хранятся в таблице `schema_migrations`, одновременный запуск двух экземпляров защищён `pg_advisory_lock`.

```
users 1──* exams 1──* questions 1──* options
  1                1
  │                │
  *                *
attempts ──────────┘
  1
  │
  *
answers *──1 questions
```

| Таблица | Назначение | Ключевые ограничения |
| --- | --- | --- |
| users | преподаватели и студенты | `email UNIQUE`, `role IN ('teacher','student')` |
| exams | экзамены | `author_id -> users`, длительность 1..600 мин |
| questions | вопросы | `exam_id -> exams ON DELETE CASCADE` |
| options | варианты ответа | `question_id -> questions ON DELETE CASCADE` |
| attempts | попытки | `exam_id -> exams ON DELETE RESTRICT`, частичный уникальный индекс: одна открытая попытка на студента и экзамен |
| answers | ответы | первичный ключ `(attempt_id, question_id)`, `option_ids BIGINT[]` |

## Как устроена попытка

1. `POST /api/exams/{id}/attempts`. В транзакции проверяется, что экзамен опубликован, что у студента нет открытой попытки и что лимит не исчерпан. Сервер записывает `started_at = now` и `deadline_at = now + durationMinutes`. Если два запроса пришли одновременно, второй упрётся в уникальный индекс `uq_attempts_open` и получит 409.
2. `PUT /api/attempts/{id}/answers/{questionId}`. Строка попытки блокируется `SELECT ... FOR UPDATE`, затем проверяются статус и дедлайн, принадлежность вариантов вопросу. Ответ сохраняется через `INSERT ... ON CONFLICT DO UPDATE`.
3. `POST /api/attempts/{id}/submit`. Под той же блокировкой сервис загружает вопросы и ответы, вызывает `GradeAttempt` и сохраняет итог. Балл за вопрос ставится только при точном совпадении выбранных вариантов с правильными.
4. Фонового планировщика нет. Если время вышло, а попытку никто не завершил, она закрывается со статусом `expired` при следующем обращении к ней (чтение, ответ, новая попытка).

## Запуск (Windows, PowerShell)

Требования: Go 1.24+, Docker Desktop (или своя PostgreSQL 14+).

```powershell
git clone https://github.com/kzinvoker14-wq/online-assessment.git
cd online-assessment
Copy-Item .env.example .env
# откройте .env и замените все CHANGE_ME; пароль в DATABASE_URL = POSTGRES_PASSWORD
docker compose up -d db
go run ./cmd/api
```

PostgreSQL в контейнере слушает порт 5435 на хосте, чтобы не мешать локальной PostgreSQL на 5432. Если база своя, создайте пользователя и БД и пропишите строку подключения в `DATABASE_URL`.

Запуск сервиса вместе с базой в Docker: `docker compose --profile full up --build`.

Проверка: `http://localhost:8080/health` возвращает `{"status":"ok"}`.

Документация API: `http://localhost:8080/swagger/` (Swagger UI грузится с cdn.jsdelivr.net, нужен интернет). Спецификация лежит в `api/openapi.yaml`.

## Примеры запросов

Полный сценарий для демонстрации: `powershell -ExecutionPolicy Bypass -File .\demo\demo.ps1`. Отдельные запросы для VS Code REST Client или JetBrains HTTP Client: `demo/requests.http`.

```powershell
$b = "http://localhost:8080"
Invoke-RestMethod -Method Post "$b/api/auth/register" -ContentType "application/json" `
  -Body '{"email":"t@x.kz","password":"password123","fullName":"Teacher","role":"teacher"}'
$t = (Invoke-RestMethod -Method Post "$b/api/auth/login" -ContentType "application/json" `
  -Body '{"email":"t@x.kz","password":"password123"}').token
Invoke-RestMethod -Method Post "$b/api/exams" -Headers @{Authorization="Bearer $t"} `
  -ContentType "application/json" -Body '{"title":"SQL basics","durationMinutes":20}'
```

## Эндпоинты

| Метод | URL | Кто | Ответ |
| --- | --- | --- | --- |
| POST | /api/auth/register | все | 201 + Location |
| POST | /api/auth/login | все | 200, JWT |
| GET | /api/users/{id} | владелец | 200 |
| GET | /api/exams | все | 200 |
| POST | /api/exams | teacher | 201 + Location |
| GET | /api/exams/{id} | все | 200 |
| PUT | /api/exams/{id} | teacher | 200 / 409 |
| DELETE | /api/exams/{id} | teacher | 204 / 409 |
| POST | /api/exams/{id}/publish | teacher | 200 / 409 |
| GET | /api/exams/{id}/questions | teacher | 200 |
| POST | /api/exams/{id}/questions | teacher | 201 + Location |
| GET | /api/questions/{id} | teacher | 200 |
| PUT | /api/questions/{id} | teacher | 200 / 409 |
| DELETE | /api/questions/{id} | teacher | 204 / 409 |
| POST | /api/exams/{id}/attempts | student | 201 + Location / 409 |
| GET | /api/exams/{id}/results | teacher | 200 |
| GET | /api/attempts/{id} | владелец или автор экзамена | 200 |
| PUT | /api/attempts/{id}/answers/{questionId} | student | 204 / 400 / 409 |
| POST | /api/attempts/{id}/submit | student | 200 / 409 |

Коды ошибок: 400 некорректный JSON, тип поля, path-параметр или валидация; 401 нет или неверный токен; 403 не та роль; 404 нет ресурса или он чужой; 409 нарушено правило (опубликованный экзамен, лимит попыток, время вышло); 500 непредвиденная ошибка, детали только в логе.

## Тесты

```powershell
go test ./...
```

- `internal/service`: правила экзаменов и попыток на репозиториях в памяти и управляемых часах (дедлайн, лимит, повторная сдача, ленивое закрытие, проверка ответов).
- `internal/dto`: валидация запросов.
- `internal/handler`: коды ответа и формат ошибок через `httptest`.
- `internal/auth`: JWT (чужая подпись, просроченный токен, `alg=none`) и хеширование паролей.

## Конфигурация

Все настройки берутся из переменных окружения, локально из файла `.env` (он в `.gitignore`).

| Переменная | Обязательна | По умолчанию |
| --- | --- | --- |
| DATABASE_URL | да | |
| JWT_SECRET | да, от 32 символов | |
| HTTP_ADDR | нет | :8080 |
| JWT_TTL | нет | 12h |

Пароли хранятся как PBKDF2-SHA256 с солью и 600 000 итераций (`crypto/pbkdf2` из стандартной библиотеки Go 1.24).

## Структура

```
cmd/api/main.go                 сборка зависимостей, запуск сервера, graceful shutdown
api/openapi.yaml                спецификация OpenAPI
migrations/                     SQL-миграции (встраиваются в бинарник)
internal/config                 чтение .env и переменных окружения
internal/domain                 сущности и доменные ошибки
internal/dto                    запросы, ответы, валидация
internal/handler                HTTP-обработчики, middleware, единая обработка ошибок
internal/service                бизнес-логика и проверка ответов
internal/repository             интерфейсы репозиториев
internal/repository/postgres    реализация на PostgreSQL
internal/auth                   JWT и хеширование паролей
internal/migrate                применение миграций
demo/                           сценарий демонстрации
```

## Ограничения

- Только вопросы с выбором вариантов. Открытых ответов и эссе нет, их нельзя проверить автоматически.
- За `multiple` нет частичных баллов: один правильный из двух даёт 0.
- Роль `teacher` при регистрации может выбрать любой. В реальной системе её выдавал бы администратор.
- Нет прокторинга: сервер не знает, что студент делает в других вкладках.
- Время считается по часам сервера без запаса на задержку сети, ответ, пришедший через секунду после дедлайна, отклоняется.
- Просроченная попытка остаётся `in_progress` в ведомости, пока к ней не обратились.
- Порядок вопросов и вариантов одинаковый для всех студентов.
- JWT нельзя отозвать до истечения срока.
