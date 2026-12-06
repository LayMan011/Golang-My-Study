golang project

## Уроки, разделы и прохождение (Lessons)

Приложение вызывает отдельный сервис Lessons по gRPC. Для локального запуска
подготовьте `.env` по образцу `.env.example` и поднимите инфраструктуру основного приложения.

```bash
make env-up            # PostgreSQL в Docker
make env-port-forward  # Доступ к PostgreSQL с хоста через 127.0.0.1:5432
make redis-up          # Redis в Docker
make migrate-up        # После готовности PostgreSQL
```

Этим командам `GOPRIVATE` не нужен. Для запуска также поднимите отдельный сервис
Lessons на порту 9092. Для запуска или сборки основного приложения добавьте
`github.com/diekinari/lessons` к действующему `GOPRIVATE` на время выбранной
команды. `go env GOPRIVATE` учитывает переменную окружения и сохранённую
конфигурацию Go. Если список пуст, Lessons станет его единственной записью.

```bash
current_goprivate="$(go env GOPRIVATE)"
lessons_goprivate="${current_goprivate:+$current_goprivate,}github.com/diekinari/lessons"

# Запуск с локальным сервисом Lessons
LESSONS_GRPC_ADDR=localhost:9092 make project-run

# Или сборка приложения
go build ./cmd/learning_progress
```

При запуске `progress` в Docker Desktop значение по умолчанию —
`host.docker.internal:9092`; оно подходит для опубликованного на Mac порта Lessons.
Для сервисов в общей Docker-сети укажите `LESSONS_GRPC_ADDR=lessons:9092`.
В контейнер также передаётся существующая переменная `SECTER_KEY_FOR_JWT`
(название сохранено из текущего приложения).

Все новые маршруты требуют `Authorization: Bearer <access_token>` и активную
сессию Redis. Токен должен содержать положительный `user_id`. Автор курса меняет
содержимое; автор и записанный участник читают программу и уроки. Отмечать
прохождение и читать `/progress/me` может участник с собственной записью на курс.
`user_id`, `course_id` и `enrollment_id` не принимаются в JSON этих операций:
пользователь берётся из авторизации, курс — из пути, запись — из основной БД.

Пути ниже имеют префикс `/api/v1`:

| Метод | Путь | Доступ |
|---|---|---|
| GET | `/themes/{course_id}/program` | Автор или участник |
| POST | `/themes/{course_id}/lessons` | Автор |
| GET | `/themes/{course_id}/lessons/{lesson_id}` | Автор или участник |
| PATCH | `/themes/{course_id}/lessons/{lesson_id}` | Автор |
| DELETE | `/themes/{course_id}/lessons/{lesson_id}?expected_revision=...` | Автор |
| POST | `/themes/{course_id}/sections/{section_id}/lessons/reorder` | Автор |
| POST | `/themes/{course_id}/lessons/{lesson_id}/move` | Автор |
| POST | `/themes/{course_id}/sections` | Автор |
| PATCH | `/themes/{course_id}/sections/{section_id}` | Автор |
| DELETE | `/themes/{course_id}/sections/{section_id}?expected_revision=...` | Автор |
| POST | `/themes/{course_id}/sections/reorder` | Автор |
| POST | `/themes/{course_id}/lessons/{lesson_id}/complete` | Участник |
| GET | `/themes/{course_id}/progress/me` | Участник |

Создание раздела:

```json
{
  "section_id": "75059680-48ab-4e22-af34-3299c2913b16",
  "title": "Введение",
  "expected_revision": 0
}
```

Создание урока в существующем разделе:

```json
{
  "lesson_id": "2409a750-a793-44da-a33c-65868b535572",
  "section_id": "75059680-48ab-4e22-af34-3299c2913b16",
  "title": "Первый урок",
  "body": "Содержание урока",
  "video_url": "",
  "expected_revision": 1
}
```

UUID создания формирует вызывающий клиент один раз и сохраняет при повторе запроса.
`expected_revision` — ревизия программы Lessons из последнего ответа; это отдельное
значение, не `Theme.Version`. Поле обязательно, в том числе при значении `0`.
При `409` перечитайте программу и согласуйте изменение; автоматического повтора
изменяющих RPC нет. Ответы создания содержат сущность и `program_revision`, остальные
изменения программы возвращают новую `program_revision`.

PATCH урока принимает `title`, `body`, `video_url` и обязательный `expected_revision`.
Переданные поля попадают в маску изменения, отсутствующие сохраняются.
Пустой `video_url` удаляет ссылку. Для перестановки передайте полный упорядоченный
`lesson_ids` внутри раздела или `section_ids` курса и `expected_revision`.
Перемещение принимает `target_section_id`, `target_position` (с 1) и
`expected_revision`. Переименование раздела принимает `title` и `expected_revision`.
Удаление раздела разрешено только для пустого раздела по правилам Lessons.

POST `/complete` отправляется без тела. Повтор сохраняет первую дату прохождения.
GET `/progress/me` читает актуальные уроки, разделы и прогресс из Lessons.
Существующие старые поля прогресса в `themes_user` и расчёт старой статистики
этими маршрутами не обновляются; они не являются источником нового прогресса уроков.

Ошибки: `400` — неверный запрос; `401` — нет активной авторизации;
`403` — нет прав; `404` — курс или сущность не найдены; `409` — конфликт ревизии
или состояния; `429` — исчерпан лимит; `502` — некорректный ответ Lessons;
`503` — Lessons недоступен; `504` — превышен срок ожидания.

## Очистка Lessons после удаления

Перед запуском новой версии приложения примените миграцию
`000008_lessons_cleanup_outbox`:

```bash
make migrate-up
```

Миграция добавляет очередь `progress.lessons_cleanup_outbox` и два триггера:

- Удаление курса из `progress.themes` сохраняет задание `DeleteCourseContent`.
- Удаление записи из `progress.themes_user` сохраняет `DeleteEnrollmentProgress`
  с исходными `theme_id` и ID записи. Это работает и при каскадном удалении
  участника через удаление пользователя.

Задание фиксируется той же транзакцией, что и удаление. При rollback задания нет.
При каскадном удалении курса достаточно одного задания очистки всего курса.
Ранее удалённые до установки миграции сущности автоматически не восстанавливаются
в очередь.

Фоновый обработчик в основном приложении вызывает соответствующий RPC после
commit. Успешный ответ DELETE означает удаление в основной БД; очистка Lessons
выполняется асинхронно. Новые проверки доступа читают основную БД и перестают
давать доступ к удалённым сущностям сразу.

При недоступности Lessons задание сохраняется. Повторы идут с задержкой от
1 секунды до 5 минут без ограничения числа попыток. Перезапуск приложения
продолжает обработку. Потеря ответа RPC может привести к повторной доставке;
оба RPC очистки идемпотентны. Не переиспользуйте удалённые ID курсов и записей.

Обработчик резервирует задание на 30 секунд; истёкшая резервация может быть
получена другим экземпляром. Токен резервации защищает подтверждение от
запоздавшего обработчика. При остановке приложения обработчик завершается до
закрытия gRPC-соединения и пула PostgreSQL. Отсутствие таблицы очереди даёт
ошибку при запуске — сначала необходимо применить миграции.

Для диагностики очереди:

```sql
SELECT id, kind, course_id, enrollment_id, attempts,
       next_attempt_at, locked_until, last_error
FROM progress.lessons_cleanup_outbox
ORDER BY id;
```

Интеграционный тест миграций, удаления, rollback, повторов и конкурентной
обработки запускается на отдельной тестовой PostgreSQL-базе. Имя базы должно
начинаться с `lessons_cleanup_test`; тест удаляет её тестовые данные:

```bash
LESSONS_CLEANUP_TEST_DSN='postgres://test:test@localhost:55439/lessons_cleanup_test?sslmode=disable' \
  go test -race -tags=integration ./internal/integrations/lessons/cleanup/postgres
```

Откат миграции удаляет и очередь с ещё не обработанными заданиями. Перед откатом
нужно дождаться опустошения очереди или отдельно сохранить её содержимое.
