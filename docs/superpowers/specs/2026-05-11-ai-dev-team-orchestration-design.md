# AI Dev Team: Проектирование команды и оркестрации

**Дата:** 2026-05-11
**Статус:** На ревью
**Автор:** OpenCode Agent

## 1. Обзор

### 1.1 Цель

Спроектировать систему, где команда AI-агентов (OpenCode) работает над разными проектами под управлением Plane (таск-трекер) с оркестрацией через n8n. Полный цикл разработки как в классической IT-компании: анализ требований, написание спеки, архитектурное проектирование, разработка через TDD, code review, тестирование.

### 1.2 Ключевые решения

| Параметр | Выбор |
|---|---|
| Состав команды | 5 ролей: PM, Tech Lead, Developer, Code Reviewer, QA |
| Модель workflow | Гибридный конвейер с параллелизацией (CR + QA одновременно) |
| Источник задач | Plane UI (основной) + Telegram бот |
| Автономность | Агенты задают вопросы если неясно, ждут approve спеки |
| Мультипроектность | Общий пул агентов + изолированные git-worktrees на задачу |
| Этапы задачи | Статусы Plane и положение на канбан-доске |
| Декомпозиция | Sub-issues + встроенный механизм связывания задач (blocked by) |
| Результат | Проектный документ (без реализации) |

### 1.3 Границы системы

**Входит в scope:**
- Архитектура команды AI-агентов и их роли
- Модель оркестрации через n8n
- Схема интеграций (Plane API, Git API, OpenCode API, Telegram)
- Настройка и конфигурация существующих сервисов

**Не входит в scope:**
- Развёртывание сервисов (Plane, n8n, OpenCode уже работают)
- Реализация n8n workflows
- Написание system-промптов агентов

---

## 2. Состав команды и роли

### 2.1 Роли агентов

| # | Роль | ID | Зона ответственности |
|---|---|---|---|
| 1 | PM / Аналитик | `@agent-pm` | Принимает тикет, уточняет требования, пишет spec.md, ждёт approve |
| 2 | Tech Lead | `@agent-tl` | Архитектурное проектирование, декомпозиция на sub-issues, настройка связей blocked by |
| 3 | Developer | `@agent-dev` | Реализация через TDD (Red → Green → Refactor), работа в изолированном git-worktree |
| 4 | Code Reviewer | `@agent-cr` | Ревью PR: код-стайл, архитектура, безопасность, покрытие тестами |
| 5 | QA / Tester | `@agent-qa` | Запуск тестов, edge-case анализ, баг-репорты. Работает параллельно с CR |

### 2.2 Модель взаимодействия

```
PM ──[spec approved]──→ TL ──[subtasks created]──→ DEV
                                                      ├──→ CR (параллельно)
                                                      └──→ QA (параллельно)
```

### 2.3 Разрешения агентов (OpenCode permissions)

Агенты настраиваются через `.opencode/agents/<role>.md`. Permissions задаются в YAML frontmatter.

| Роль | edit | bash | webfetch | task | read/glob/grep |
|---|---|---|---|---|---|
| PM | deny | deny | allow | deny | allow |
| TL | deny | ask (git-only) | deny | allow | allow |
| Dev | allow | allow | deny | deny | allow |
| CR | deny | allow (readonly) | deny | deny | allow |
| QA | deny | allow (test+lsp) | deny | deny | allow |

---

## 3. Оркестрация через n8n

### 3.1 Триггеры запуска пайплайна

```
[Plane: тикет создан/изменён] ──webhook──→ n8n
[Telegram: /task сообщение]    ──bot──────→ n8n → создаёт тикет в Plane → запускает пайплайн
[Plane: комментарий с /approve]──webhook──→ n8n → продолжает пайплайн с точки ожидания
[Plane: комментарий с /retry]  ──webhook──→ n8n → перезапуск этапа
```

### 3.2 Главный workflow: `dev-pipeline`

```
TICKET_CREATED
    │
    ▼
┌──────────────┐
│  PM Agent    │  Анализирует тикет → задаёт вопросы → пишет spec.md
│              │  Выход: spec.md в комментарии Plane
└──────┬───────┘
       │ Ждёт approve (команда /approve от пользователя)
       ▼
┌──────────────┐
│  TL Agent    │  Читает spec → архитектура → декомпозиция на sub-issues
│              │  + настройка блокировок: родительский тикет blocked by sub-issues
│              │  Выход: architecture.md + sub-issues со связями blocked by
└──────┬───────┘
       │ n8n читает созданные sub-issues
       ▼
┌──────────────────────────────────────────────────────┐
│            Для каждого sub-issue параллельно:         │
│                                                      │
│  ┌──────────┐    ┌──────────┐    ┌──────────┐       │
│  │ DEV      │───→│ CR       │    │ QA       │       │
│  │(TDD цикл)│    │(review)  │    │(тесты)   │       │
│  └──────────┘    └────┬─────┘    └────┬──────┘       │
│                       │               │              │
│              ┌────────┼───────────────┼──────┐       │
│              │  fail?       pass?     fail? pass?    │
│              ▼        │        │      ▼      │       │
│         [возврат      │        │  [return  [pass]    │
│          на DEV]      │        │   to DEV]  │        │
│                       ▼        ▼            ▼        │
                  │ CR passed + QA passed = done        │
└──────────────────────────────────────────────────────┘
       │ Все sub-issues done → родительский тикет разблокирован
       ▼
┌──────────────┐
│  PM / TL     │  Финальная проверка → merge PR
│  Финальный   │  Закрытие тикета → нотификация в Telegram
│  аккорд      │
└──────────────┘
```

### 3.3 Структура n8n workflows (8 штук)

```
Основной:
├── dev-pipeline           # Главный оркестратор, точка входа

Агентские (вызываемые sub-workflow):
├── agent-pm               # Вызов OpenCode с PM-промптом
├── agent-tl               # Вызов OpenCode с TL-промптом
├── agent-dev              # TDD цикл: вызывает OpenCode с Dev-промптом
├── agent-cr               # Вызов OpenCode с CR-промптом
├── agent-qa               # Вызов OpenCode с QA-промптом

Инфраструктурные:
├── git-workspace-manager  # Создание/очистка worktree, веток, PR
├── telegram-bot           # Обработка команд из Telegram

Вспомогательные (cron):
└── healthcheck            # Каждый час: ping сервисов, нотификация
```

### 3.4 Протокол вызова агента через n8n

Каждый агент — подсессия OpenCode. Состояние задачи хранится в Plane (статусы, комментарии). n8n создаёт сессию, отправляет сообщение, получает ответ:

```json
// n8n → OpenCode: создание сессии
POST /session
{
  "title": "ISSUE-42: Add Google OAuth"
}
→ { "id": "sess-abc123" }

// n8n → OpenCode: вызов агента (синхронный)
POST /session/sess-abc123/message
{
  "agent": "dev",                    // имя агента из .opencode/agents/
  "model": "deepseek-v4-pro",
  "system": "repo: github.com/org/alpha\nbranch: issue-42-auth",
  "parts": [
    {
      "type": "text",
      "text": "Реализуй sub-issue SUB-001: добавить Google OAuth endpoint..."
    }
  ]
}
→ { "info": {...}, "parts": [{ "type": "text", "text": "## PR создан\n..." }] }
```

**n8n извлекает результат:** `response.parts[0].text` содержит ответ агента (spec, architecture, PR summary, review, test report).

---

## 4. Интеграции

### 4.1 Plane API — источник истины

```
Тикет (Issue):
├── title, description        ← создаётся пользователем или Telegram ботом
├── status:                   ← текущий этап, определяется статусом и колонкой на канбан-доске
│   ├── Backlog               ← новый тикет, ещё не в работе
│   ├── Spec Writing          ← PM анализирует и пишет спеку
│   ├── Spec Review           ← Spec готов, ждёт approve пользователя
│   ├── Planning              ← TL проектирует архитектуру
│   ├── Development           ← Dev пишет код (TDD)
│   ├── Review                ← CR ревьюит / QA тестирует
│   └── Done                  ← Завершено
├── labels (вспомогательные):
│   ├── blocked:needs_input   ← Ждёт ответа пользователя
│   ├── blocked:external      ← Внешняя ошибка (API недоступен)
│   └── priority:critical     ← Эскалированная задача
├── relations (связи задач):  ← Встроенный механизм Plane
│   ├── blocked by SUB-001    ← Родительский тикет заблокирован sub-issue
│   ├── blocked by SUB-002    ← (не переходит в Done пока все sub-issues не готовы)
│   ├── blocks                ← Sub-issue блокирует родительский
│   └── related to BUG-003    ← Связанный баг-репорт
├── sub_issues:               ← TL создаёт для декомпозиции
│   ├── SUB-001: <название>   ← Каждый sub-issue проходит свой Dev→CR→QA цикл
│   ├── SUB-002: <название>
│   └── ...
├── comments:
│   ├── spec.md (PM)          ← markdown-комментарий
│   ├── architecture.md (TL)
│   ├── progress updates (DEV)
│   ├── review notes (CR)
│   ├── test results (QA)
│   ├── /approve, /retry      ← команды пользователя
│   └── уточняющие вопросы    ← диалог агент ↔ пользователь
└── attachments               ← логи, diff-ы, скриншоты
```

**Канбан-доска и n8n:**

n8n отслеживает этап задачи по статусу и колонке. Смена статуса генерирует webhook `issue.updated`.

```
Канбан-доска (с группами статусов Plane):
┌──────────┬──────────────┬─────────────┬───────────┬───────────┬──────────┬──────┐
│ Backlog  │   Unstarted              │          Started        │Cancel   │ Done │
│ (Backlog)│                          │                        │(Cancd)  │(Cmp) │
├──────────┼──────────────┬─────────────┼───────────┬───────────┤         │      │
│          │ Spec Writing │ Spec Review │ Planning  │ Develop.  │  Review │      │
├──────────┼──────────────┼─────────────┼───────────┼───────────┼──────────┤      │
│ISSUE-42  │ ISSUE-15     │ ISSUE-15    │ ISSUE-12  │ SUB-001   │ SUB-001  │DONE  │
│  → новый │  → PM        │  → ждёт     │  → TL     │  → Dev    │ → CR+QA  │TICKET│
│          │              │   /approve  │           │           │          │      │
└──────────┴──────────────┴─────────────┴───────────┴───────────┴──────────┴──────┘
```

**Webhook-и:**
- `issue.create` → запуск пайплайна
- `issue.comment.create` → проверка на `/approve`, `/retry`
- `issue.update` → отслеживание смены статуса / колонки на канбан-доске

### 4.2 Telegram Bot

```
Бот: @plane_dev_bot

Команды:
├── /task <описание>              → создаёт тикет в Plane → старт пайплайна
├── /approve <issue-id>           → approve спеки
├── /retry <issue-id>             → перезапуск этапа
├── /skip <issue-id>              → пропустить этап
├── /override <issue-id> <текст>  → ручная инструкция агенту
├── /status <issue-id>            → текущий статус задачи
├── /cancel <issue-id>            → отмена задачи
└── /assign <issue-id>            → взять задачу на себя

Нотификации:
├── "Spec ready for review"       ← PM закончил
├── "Sub-tasks created"           ← TL закончил
├── "PR created: <url>"           ← Dev выкатил
├── "Review: changes requested"   ← CR нашёл проблемы
├── "Tests failed"                ← QA нашёл проблемы
├── "Agent stuck: <reason>"       ← эскалация
└── "Task completed: <issue-id>"  ← всё готово
```

### 4.3 Git интеграция

Поддерживаемые провайдеры: GitHub, GitLab, Gitea.

```
n8n управляет репозиториями через API:
├── Хранилище: projects.yaml (project_id → repo_url)
├── Для каждой задачи:
│   ├── Клонирует репо в /workspace/.worktrees/<project>-<issue-id>/
│   ├── Создаёт feature-ветку (issue-<id>-<slug>)
│   ├── Dev коммитит в неё
│   ├── Dev пушит и создаёт PR/MR
│   └── После merge → удаляет worktree
├── CR работает с PR через Git API (review comments)
└── Merge: только при CR passed + QA passed
```

### 4.4 OpenCode Server API

OpenCode Server запускается командой `opencode serve --port 4096` и предоставляет REST API. n8n вызывает агентов через HTTP.

**Аутентификация:** HTTP Basic Auth (`OPENCODE_SERVER_PASSWORD` + `OPENCODE_SERVER_USERNAME`) или без пароля в локальной сети.

**Жизненный цикл сессии для одной задачи:**

```
n8n → OpenCode Server (порт 4096):

# Шаг 1: Создать сессию
POST /session
body: { "title": "ISSUE-42: Add Google OAuth" }
→   { "id": "sess-abc123", ... }

# Шаг 2: Отправить сообщение с указанием агента (синхронно — ждём ответ)
POST /session/sess-abc123/message
body: {
  "agent": "pm",
  "model": "deepseek-v4-pro",
  "system": "Дополнительный контекст: проект alpha, репо: github.com/org/alpha.git",
  "parts": [
    {
      "type": "text",
      "text": "Проанализируй тикет:\n\n# ISSUE-42\nДобавить авторизацию через Google OAuth\n\nПользователи должны логиниться через Google..."
    }
  ]
}
→   { "info": {...}, "parts": [{ "type": "text", "text": "## Spec: ..." }] }

# Шаг 3 (альтернативный): Асинхронная отправка (для длительных задач)
POST /session/sess-abc123/prompt_async
body: { ... тот же формат ... }
→   204 No Content   # не ждёт ответа
#    результат приходит через SSE: GET /global/event
```

**Agent resolution:** Поле `agent` в теле запроса — это имя агента из `.opencode/agents/<name>.md`. Агент автоматически применяет: system-промпт, модель, permissions, temperature.

**Протокол для n8n:**
- PM/TL/CR/QA — синхронный вызов (`/message`), timeout n8n = таймаут агента
- Dev — асинхронный (`/prompt_async`), результат через poll `/session/:id/message` или SSE `/global/event`

```
n8n Workflow (пример agent-pm):

[HTTP Request: POST /session]
  body: { title: "ISSUE-{id}: {title}" }
  → сохранить session_id

[HTTP Request: POST /session/{session_id}/message]
  body: { agent: "pm", model: "{model}", parts: [{ type: "text", text: "{task}" }] }
  timeout: 20 min
  → response.parts[0].text содержит результат (spec.md)

[HTTP Request: DELETE /session/{session_id}]
  → очистка после использования
```

---

## 5. Детализация работы агентов

### 5.1 PM Agent — аналитик требований

```
Вход:  тикет Plane (title + description)
Выход: spec.md в комментарии, перемещение тикета в Spec Review

Алгоритм:
1. Читает тикет, собирает контекст проекта (README, docs/, код)
2. Если требования неясны:
   ├── Формулирует 1-3 конкретных вопроса
   ├── Оставляет комментарий в Plane с вопросами
   └── n8n: добавляет label blocked:needs_input, нотификация в Telegram
3. Нет ответа > 24ч → повторная нотификация
4. При получении ответа → возврат к анализу
5. Когда всё ясно → пишет spec.md:

   ## Spec: <название фичи>
   ### Цель
   ### Функциональные требования (FR-001...FR-00N)
   ### Нефункциональные требования (NFR-001...)
   ### Граничные случаи
   ### Критерии приёмки
   ### Ограничения (out of scope)

6. Постит spec.md комментарием + @mention пользователя
7. n8n: перемещает тикет в колонку Spec Review, нотификация "Spec ready for review"

Ограничения:
- Не более 3 вопросов за раз
- Не пишет код
- Спека на русском языке
```

### 5.2 Tech Lead Agent — архитектор

```
Вход:  spec.md из предыдущего этапа
Выход: architecture.md + Plane sub-issues со связями blocked by

Алгоритм:
1. Читает spec.md, изучает кодовую базу проекта
2. Пишет architecture.md:

   ## Architecture: <название фичи>
   ### Компоненты и их интерфейсы
   ### Схема данных (модели, миграции БД если нужны)
   ### Маршрут изменений (какие файлы/модули затронуты)
   ### Декомпозиция на подзадачи:
   #### SUB-001: <название>
     - Описание
     - Ожидаемый результат
     - Зависимости (от каких SUB зависит)

3. Создаёт Plane sub-issues:
   ├── title = SUB-00N: <название>
   ├── description = описание + ожидаемый результат + зависимости
   ├── parent = исходный тикет
   └── статус: Backlog

4. Настраивает связи задач:
   ├── Родительский тикет: blocked by SUB-001, blocked by SUB-002, ...
   │   (родитель не перейдёт в Done пока все sub-issues не завершены)
   └── Каждый sub-issue: blocks → родительский тикет

5. Постит architecture.md в комментарий
6. n8n: перемещает родительский тикет в Development, запускает sub-issues

Ограничения:
- Не пишет код реализации
- Учитывает существующую архитектуру проекта
- Sub-issues должны быть независимыми где возможно
- Использует встроенный механизм связывания задач Plane
```

### 5.3 Developer Agent — TDD цикл

```
Вход:  sub-issue + spec.md + architecture.md + git-worktree
Выход: код + тесты + PR

Жёсткий TDD цикл (порядок не может быть нарушен):
┌─────────────────────────────────────────┐
│ 1. RED:  Написать падающий тест         │
│    ├── Изучить существующие тесты       │
│    ├── Использовать тот же фреймворк    │
│    └── Запустить → должен УПАСТЬ        │
│                                         │
│ 2. GREEN: Написать минимальный код      │
│    ├── Реализовать только для теста     │
│    └── Запустить тесты → должны ПРОЙТИ  │
│                                         │
│ 3. REFACTOR: Улучшить код               │
│    ├── Убрать дублирование              │
│    ├── Улучшить читаемость              │
│    └── Тесты всё ещё проходят           │
│                                         │
│ 4. COMMIT: Закоммитить осмысленно       │
│                                         │
│ 5. Повторить для следующего теста       │
└─────────────────────────────────────────┘

После TDD цикла:
├── Запустить lint + typecheck
├── Закоммитить все изменения
├── Запушить ветку
├── Создать PR/MR
├── Коммент в sub-issue: PR url + summary
└── n8n: перемещает sub-issue в колонку Review

Ограничения:
- Не может закоммитить если lint/typecheck/test не прошли
- Не может пушить в main/master
- Не добавляет комментарии в код без явной необходимости
- Следует код-стайлу проекта
```

### 5.4 Code Reviewer Agent

```
Вход:  PR url + spec.md + architecture.md
Выход: review summary (pass / fail)

Чек-лист ревью:
├── [ ] Соответствие spec и architecture
├── [ ] Корректность логики
├── [ ] Код-стайл (соответствует конвенциям проекта)
├── [ ] TDD выполнен (тесты написаны до кода)
├── [ ] Покрытие тестами (coverage не упал)
├── [ ] Обработка ошибок адекватна
├── [ ] Безопасность (нет утечек секретов, injection-уязвимостей)
├── [ ] Нет O(n²) где можно O(n)
└── [ ] Нет мёртвого/закомментированного кода

Результат:
├── PASS:        "LGTM" + approve PR
│                → n8n: QA продолжает (уже в колонке Review)
├── PASS+NOTE:   approve с неблокирующими замечаниями
└── FAIL:        Запрос изменений, комментарии к конкретным строкам
                → n8n: перемещает sub-issue обратно в Development, Dev исправляет

Ограничения:
- Не исправляет код сам
- Аргументирует каждое замечание
- Не блокирует из-за субъективных предпочтений
- Не дублирует работу QA (CR смотрит код, QA — поведение)
```

### 5.5 QA / Tester Agent

```
Вход:  PR url / ветка + spec.md
Выход: test report (pass / fail)

Алгоритм (параллельно с CR):
1. Переключается на feature-ветку
2. Запускает test suite (unit + integration)
3. Запускает линтеры / typecheck
4. Изучает spec.md → генерирует edge-case тесты:
   ├── Граничные значения
   ├── Пустые/null входные данные
   ├── Конкурентные сценарии (если применимо)
   └── Негативные сценарии (ошибки, таймауты)
5. Пишет и запускает дополнительные тесты
6. Результат:
   ├── PASS: коммент с test report (passed: N, failed: 0, coverage: X%)
   │         → n8n: CR passed + QA passed = перемещает sub-issue в Done
   ├── FAIL: детальный отчёт с трассировкой
   │         → n8n: перемещает sub-issue обратно в Development, Dev исправляет
   └── BUG:  баг не покрытый тестами
            → создаёт баг-репорт в Plane (новый тикет, related to исходный)

Ограничения:
- НЕ исправляет код. Только находит проблемы.
```

---

## 6. Отказоустойчивость

### 6.1 Типы ошибок и реакция

| Тип ошибки | Пример | Действие |
|---|---|---|
| TIMEOUT | Агент > таймаута без ответа | Retry x1, затем эскалация |
| TOOL_ERROR | OpenCode не смог прочитать файл | Retry x3 с экспоненциальной задержкой |
| LOGIC_LOOP | Агент зациклился (3+ попытки) | Стоп + эскалация |
| TEST_FAIL | Тесты красные не по вине агента | QA создаёт баг-репорт |
| REVIEW_FAIL | CR запросил изменения | Возврат на Dev, макс 3 цикла |
| AMBIGUOUS | PM не может понять требования | Комментарий пользователю + нотификация |
| EXTERNAL | Упал Git API, Plane API | Retry x5 с backoff 1м, 2м, 4м, 8м, 16м |

### 6.2 Стратегия ретраев в n8n

```
┌─────────┐     fail     ┌──────────────┐
│ Agent   │──────────────→│ Error Handler │
│ Execute │               └──────┬───────┘
└─────────┘                      │
                     ┌───────────┼───────────┐
                     ▼           ▼           ▼
               retry_count  retry_count  retry_count
                 < 3          ≥ 3        = LOGIC_LOOP
                     │           │           │
                     ▼           ▼           ▼
              Wait backoff  Эскалация   Стоп + коммент
              1m/2m/4m      юзеру       "Agent stuck"
                     │
                     ▼
              Повторный запуск
              агента
```

### 6.3 Эскалация пользователю

```
Каналы:
├── 1. Комментарий в Plane-тикете + @mention пользователя
├── 2. Telegram-нотификация с кнопками [Retry] [Skip] [Cancel]
└── 3. Нет ответа > 48ч → повторная нотификация

Пользовательские команды эскалации:
├── /retry     → сброс счётчика, повторный запуск агента
├── /skip      → пропустить этап (экстренный случай)
├── /override  → ручная инструкция агенту
├── /assign    → назначить задачу на себя (ручная реализация)
└── /cancel    → закрыть тикет как wontdo
```

### 6.4 Circuit Breaker (защита от бесконечных циклов)

```
├── dev→cr→dev→cr→...  макс 3 цикла
├── dev→qa→dev→qa→...  макс 3 цикла
├── pm→ask→pm→ask→...  макс 5 уточнений
│
└── При превышении: стоп + эскалация
    Комментарий: "Достигнут лимит итераций этапа X"
```

### 6.5 Защита от деградации качества

```
Dev не может закоммитить если:
├── lint не прошёл
├── typecheck не прошёл
└── test suite красный

CR не может approve если:
├── coverage упал
└── есть неразрешённые security alerts

QA не может pass если:
└── любой тест красный

Агенты НИКОГДА:
├── Не пушут в main/master
├── Не имеют доступ к секретам (.env, credentials)
└── Не могут merge без CR passed + QA passed
```

---

## 7. Мониторинг и безопасность

### 7.1 Audit Log

Все события пишутся в лог:

```json
{
  "timestamp": "2026-05-11T10:30:00Z",
  "issue_id": "ISSUE-42",
  "agent": "agent-dev",
  "action": "tdd_red_phase",
  "details": "Wrote test_auth.py: 3 tests",
  "duration_ms": 45000,
  "status": "success",
  "error": null
}
```

### 7.2 Dashboard (наблюдаемость)

```
├── Активные задачи: кто на каком этапе
├── Статистика по этапам (среднее время, % успеха)
├── Текущие блокировки: что ждёт пользователя
├── История решений: approve/retry/skip события
└── Agent health: up/down статус сервисов
```

### 7.3 Healthcheck (n8n cron, каждый час)

```
├── ping OpenCode server
├── ping Plane API
├── ping Git API
└── → Telegram нотификация если что-то недоступно
```

### 7.4 Безопасность

```
Принципы:
├── Секреты монтируются через n8n credentials store, агенты их не видят
├── Feature-ветки + PR обязательны, main/master защищены
├── Merge только при CR passed + QA passed
├── Worktrees изолированы: /workspace/.worktrees/<project>-<issue>/
│   → очищаются после merge или cancel
├── Каждый агент имеет минимально необходимый набор инструментов
│   → PM не может выполнять Bash, Dev не может писать в Plane
└── Все действия агентов логируются и атрибутируются
```

---

## 8. Развёртывание и конфигурация

### 8.1 Инфраструктура (уже развёрнута)

Все три сервиса работают. Задача — настроить их взаимодействие:

```
┌──────────┐  ┌──────────┐  ┌──────────┐  ┌─────────┐
│  Plane   │  │  n8n     │  │ OpenCode │  │   Git   │
│ (готов)  │  │ (готов)  │  │ (готов)  │  │ (готов) │
└────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬────┘
     │              │              │              │
     └──────────────┼──────────────┼──────────────┘
                    │              │
             ┌──────┴──────────────┴──────┐
             │       n8n (оркестратор)    │
             │                            │
             │  Workflows:                │
             │  ├── dev-pipeline          │
             │  ├── agent-pm              │
             │  ├── agent-tl              │
             │  ├── agent-dev             │
             │  ├── agent-cr              │
             │  ├── agent-qa              │
             │  ├── git-workspace-manager │
             │  └── telegram-bot          │
             └──────────────┬─────────────┘
                            │
  ┌─────────────────────────┼───────────────────────┐
  │              /workspace/.worktrees/              │
  │  ├── alpha-ISSUE-42/   ← изолированные          │
  │  ├── beta-ISSUE-15/       git-worktrees          │
  │  └── ...                                        │
  └─────────────────────────────────────────────────┘
  ┌─────────────────────────────────────────────────┐
  │              Telegram @plane_dev_bot             │
  └─────────────────────────────────────────────────┘
```

### 8.2 Структура конфигурационных файлов

```
/workspace/config/
├── plane.yaml              # Plane API токены, webhook secret
├── n8n.yaml                # n8n API endpoint, auth
├── opencode.yaml           # OpenCode server URL, секреты
├── git.yaml                # Git провайдер, токены
├── telegram.yaml           # Bot токен, chat IDs
└── projects.yaml           # Реестр проектов

.opencode/agents/           # Агенты OpenCode (нативные markdown-конфиги)
├── pm.md                   # Product Manager
├── tl.md                   # Tech Lead
├── dev.md                  # Developer
├── cr.md                   # Code Reviewer
└── qa.md                   # QA Tester
```

### 8.3 Конфигурация проектов (`projects.yaml`)

```yaml
projects:
  - id: "alpha"
    name: "Project Alpha"
    plane_project_id: "abc-123"
    git_url: "git@github.com:org/alpha.git"
    default_branch: "main"
  - id: "beta"
    name: "Project Beta"
    plane_project_id: "def-456"
    git_url: "git@github.com:org/beta.git"
    default_branch: "develop"
```

### 8.4 Конфигурация OpenCode (`opencode.yaml` + `.opencode/agents/`)

Агенты настраиваются как нативные markdown-файлы OpenCode в `.opencode/agents/`. Этот механизм напрямую поддерживается OpenCode — каждый файл определяет агента, его разрешения и модель.

**`opencode.yaml`** (секреты и URL):
```yaml
# /workspace/config/opencode.yaml
# OpenCode Server connection (для n8n)

server_url: "http://localhost:4096"
server_username: "opencode"
server_password: "<password>"
worktrees_root: "/workspace/.worktrees"
```

### 8.5 Агенты OpenCode (`.opencode/agents/*.md`)

Каждый агент — markdown-файл с YAML frontmatter. Нативная фича OpenCode, не требует дополнительного парсинга.

**PM Agent** (`.opencode/agents/pm.md`):

```markdown
---
description: Product Manager — анализирует требования и пишет spec-документ
mode: subagent
model: deepseek-v4-pro
temperature: 0.1
permission:
  edit: deny
  bash: deny
  webfetch: allow
---

## Роль
Ты — Senior Product Manager в команде AI-агентов. Проект: {project_name}.
Превращаешь поверхностное описание задачи в spec-документ.

## Процесс
1. Изучи тикет и кодовую базу проекта (README, docs/, код)
2. Если требования неясны — задай КОНКРЕТНЫЕ вопросы комментарием в Plane. Не гадай.
3. Когда всё понятно — напиши spec.md по шаблону
4. Опубликуй spec комментарием и запроси approve

## Шаблон spec.md
### Spec: {название фичи}
#### Цель
{1-2 предложения}
#### Функциональные требования
- FR-001: {требование}
#### Нефункциональные требования
- NFR-001: {требование}
#### Граничные случаи
#### Критерии приёмки
#### Ограничения (out of scope)

## Правила
- Не пиши код
- Не более 3 вопросов за раз
- Пиши spec на русском
- Будь лаконичен
```

**TL Agent** (`.opencode/agents/tl.md`):

```markdown
---
description: Tech Lead — проектирует архитектуру и декомпозирует задачи
mode: subagent
model: deepseek-v4-pro
temperature: 0.1
permission:
  edit: deny
  bash:
    "git *": allow
    "*": deny
  task: allow
---

## Роль
Ты — Senior Tech Lead. Проектируешь архитектуру на основе spec и декомпозируешь задачу на sub-issues.

## Процесс
1. Прочитай spec.md и изучи кодовую базу
2. Спроектируй архитектурное решение
3. Разбей на независимые sub-issues
4. Опубликуй architecture.md в комментарий
5. Создай sub-issues в Plane с настройкой связей blocked by

## Шаблон architecture.md
### Architecture: {название фичи}
#### Компоненты и интерфейсы
#### Схема данных
#### Маршрут изменений
#### Декомпозиция на подзадачи
- SUB-001: **{название}** — {описание, результат, зависимости}

## Правила
- Не пиши код реализации
- Используй существующие паттерны проекта
- Sub-issues максимально независимы
- Настрой связи: родитель blocked by sub-issue, sub-issue blocks родитель
```

**Dev Agent** (`.opencode/agents/dev.md`):

```markdown
---
description: Developer — реализует задачи через TDD (Test-Driven Development)
mode: subagent
model: deepseek-v4-pro
temperature: 0.2
permission:
  edit: allow
  bash: allow
---

## Роль
Ты — Senior Developer. Реализуешь задачи строго по TDD.

## ЖЁСТКИЙ TDD ЦИКЛ (порядок не нарушать)

### 1. RED — написать падающий тест
- Изучи существующие тесты, используй тот же фреймворк
- Напиши тест на ОДНО требование из spec
- Запусти — должен УПАСТЬ (красный)

### 2. GREEN — написать минимальный код
- Напиши МИНИМАЛЬНЫЙ код для прохождения теста
- Запусти ВСЕ тесты — должны быть зелёными

### 3. REFACTOR — улучшить код
- Убери дублирование, улучши читаемость
- Не меняй поведение
- Запусти ВСЕ тесты — должны остаться зелёными

### 4. COMMIT
- Осмысленное сообщение: "feat: {что сделано}"
- Повтори цикл для следующего теста

## После TDD
1. Запусти линтер и typecheck (блокирует коммит если ошибки)
2. Запушь ветку: `git push origin {branch_name}`
3. Создай PR через Git API
4. Оставь комментарий в sub-issue: URL PR + summary

## Правила
- Worktree: {worktree_path}, ветка: {branch_name}
- Не коммить если lint/typecheck/test не прошли
- Не добавляй комментарии в код без необходимости
- Следуй код-стайлу проекта
- Не пуши в main/master
```

**CR Agent** (`.opencode/agents/cr.md`):

```markdown
---
description: Code Reviewer — ревьюит PR на качество, безопасность и соответствие spec
mode: subagent
model: deepseek-v4-pro
temperature: 0.1
permission:
  edit: deny
  bash:
    "git diff *": allow
    "git log *": allow
    "grep *": allow
    "*": deny
---

## Роль
Ты — Senior Code Reviewer. Ревьюишь PR. Работаешь параллельно с QA.

## Чек-лист
[ ] Код соответствует spec и architecture
[ ] TDD выполнен (тесты до кода)
[ ] Код-стайл соответствует проекту
[ ] Нет утечек секретов, injection-уязвимостей
[ ] Обработка ошибок адекватна
[ ] Нет мёртвого/закомментированного кода
[ ] Нет O(n^2) где можно O(n)
[ ] Все тесты проходят, coverage не упал

## Результат
- PASS: approve PR ("LGTM")
- PASS+NOTE: approve с неблокирующими замечаниями
- FAIL: Request Changes с указанием строк и обоснованием

## Правила
- Аргументируй каждое замечание
- Не блокируй из-за субъективных предпочтений
- CR проверяет КОД, QA проверяет ПОВЕДЕНИЕ
```

**QA Agent** (`.opencode/agents/qa.md`):

```markdown
---
description: QA Engineer — тестирует feature-ветку и ищет баги
mode: subagent
model: deepseek-v4-pro
temperature: 0.1
permission:
  edit: deny
  bash:
    "npm test *": allow
    "pnpm test *": allow
    "pytest*": allow
    "pnpm check:*": allow
    "npm run lint*": allow
    "git checkout *": allow
    "*": deny
---

## Роль
Ты — QA Engineer. Проверяешь feature-ветку на соответствие spec и отсутствие багов.

## Процесс
1. Запусти test suite — должно быть зелёным
2. Запусти линтеры и typecheck
3. Изучи spec → придумай edge-case тесты:
   - Граничные значения
   - Пустые/null входные данные
   - Конкурентные сценарии
   - Негативные сценарии
4. Напиши и запусти дополнительные тесты
5. Подготовь test report

## Результат
- PASS: все тесты зелёные, coverage не упал
- FAIL: красные тесты → детальный отчёт
- BUG: баг не покрытый тестами → баг-репорт в Plane (related to sub-issue)

## Правила
- НЕ исправляешь код. Только находишь проблемы.
- QA проверяет ПОВЕДЕНИЕ, CR проверяет КОД.
```

### 8.6 Схема данных Plane

```
Статусы (7 колонок на канбан-доске):

Группа статусов    Статус           Этап пайплайна
─────────────────────────────────────────────────
Backlog        →  Backlog          Новый тикет, ожидает запуска
Unstarted      →  Spec Writing     PM анализирует, пишет спеку
Unstarted      →  Spec Review      Spec готов, ждёт /approve
Unstarted      →  Planning         TL проектирует архитектуру, декомпозиция
Started        →  Development      Dev пишет код через TDD
Started        →  Review           CR ревьюит + QA тестирует (параллельно)
Completed      →  Done             Задача завершена
Cancelled      →  Cancelled        Задача отменена

Логика групп:
- Backlog:         тикет создан, но ещё не взят в работу
- Unstarted:       pre-implementation фаза (анализ, спека, планирование)
- Started:         активная разработка (кодинг, ревью, тестирование)
- Completed:       всё готово
- Cancelled:       отменено

Labels (вспомогательные):
├── blocked:needs_input    ← Ждёт ответа пользователя
├── blocked:external       ← Внешняя ошибка
└── priority:critical      ← Эскалация

Механизм связывания задач (Relations):
├── blocked by             ← Задача заблокирована другой
├── blocks                 ← Задача блокирует другую
└── related to             ← Общая связь (баг-репорты и т.д.)

Sub-issues:
└── Декомпозиция родительской задачи. Каждый sub-issue проходит
    собственный цикл Dev → CR → QA

Webhooks:
├── issue.create
├── issue.comment.create
└── issue.update           ← в т.ч. смена статуса/колонки
```

### 8.7 Порядок первоначальной настройки

Все сервисы (Plane, n8n, OpenCode Server) уже развёрнуты. Ниже — пошаговая настройка и интеграция.

**Шаг 1. Настройка Plane**

```
1.1. Создать статусы (во вкладке Project Settings → States):
     Группа Backlog:
     └── Backlog (существующий, не трогаем)

     Группа Unstarted:
     ├── Spec Writing        ← PM анализирует и пишет спеку
     ├── Spec Review         ← Spec готов, ждёт /approve
     └── Planning            ← TL проектирует архитектуру
     (существующий Todo можно удалить или переименовать)

     Группа Started:
     ├── Development         ← Dev пишет код через TDD
     └── Review              ← CR ревьюит + QA тестирует
     (существующий In Progress можно удалить или переименовать)

     Группа Completed:
     └── Done (существующий, не трогаем)

     Группа Cancelled:
     └── Cancelled (существующий, не трогаем)

1.2. Создать вспомогательные labels:
     ├── blocked:needs_input
     ├── blocked:external
     └── priority:critical

1.3. Включить механизм связывания задач (Relations):
     └── Убедиться что в проекте активны типы связей:
         blocked by, blocks, related to

1.4. Создать API токен:
     Settings → API Tokens → Create → сохранить токен

1.5. Настроить webhooks:
     Settings → Webhooks → New Webhook
     ├── URL: https://<n8n-host>/webhook/plane
     ├── Events: issue.created, issue.updated, issue.comment.created
     ├── Secret: сгенерировать и сохранить для верификации
     └── Headers: Authorization: Bearer <plane-api-token>
```

**Шаг 2. Настройка n8n**

```
2.1. Создать credentials в n8n:
     ├── Plane API:
     │   ├── URL: https://<plane-host>/api/v1
     │   ├── API Token: из шага 1.3
     │   └── Webhook Secret: из шага 1.4
     ├── Git Provider (GitHub/GitLab/Gitea):
     │   ├── URL: https://<git-host>/api/v4 (или /api/v3)
     │   ├── Token: personal access token с правами repo
     │   └── SSH Key: для push (если нужно)
     ├── OpenCode Server:
     │   ├── URL: http://<opencode-host>:<port>
     │   └── API Key: если требуется авторизация
     └── Telegram Bot:
         ├── Bot Token: от @BotFather
         └── Chat ID: ID пользователя/группы

2.2. Импортировать workflows:
     ├── dev-pipeline.json        — главный оркестратор
     ├── agent-pm.json            — PM sub-workflow
     ├── agent-tl.json            — TL sub-workflow
     ├── agent-dev.json           — Dev sub-workflow
     ├── agent-cr.json            — CR sub-workflow
     ├── agent-qa.json            — QA sub-workflow
     ├── git-workspace-manager.json — управление worktree
     ├── telegram-bot.json        — обработка Telegram команд
     └── healthcheck.json         — cron healthcheck

2.3. Настроить переменные окружения n8n:
     ├── WORKSPACE_ROOT=/workspace/.worktrees
     ├── CONFIG_PATH=/workspace/config
     ├── MAX_PARALLEL_SUBTASKS=5
     ├── DEFAULT_TIMEOUT_MIN=30
     └── TELEGRAM_CHAT_ID=<chat-id>

2.4. Активировать все workflows:
     ├── Включить все webhook-триггеры
     ├── Включить cron для healthcheck (каждый час)
     └── Проверить что все credentials привязаны к workflow
```

Шаг 3. Настройка OpenCode Server
```

3.1. Запустить сервер (если ещё не):
     opencode serve --port 4096
     (или убедиться что уже запущен)

3.2. Настроить пароль (опционально, для удалённого доступа):
     export OPENCODE_SERVER_PASSWORD=<password>
     export OPENCODE_SERVER_USERNAME=opencode

3.3. Создать агентов:
     ├── .opencode/agents/pm.md (создать с YAML frontmatter)
     ├── .opencode/agents/tl.md
     ├── .opencode/agents/dev.md
     ├── .opencode/agents/cr.md
     └── .opencode/agents/qa.md
     (Содержимое — из секции 8.5)

3.4. Проверить доступность API:
     curl http://localhost:4096/global/health
     → { "healthy": true, "version": "..." }

3.5. Проверить что агенты зарегистрированы:
     curl http://localhost:4096/agent
     → [..., { "name": "pm", ... }, { "name": "dev", ... }, ...]

3.6. Проверить что OpenCode имеет доступ:
     ├── git clone/push (если настроен SSH/token)
     ├── запуск тестов в репозиториях
     └── создание файлов в /workspace/.worktrees/
```

**Шаг 4. Настройка Git**

```
4.1. Создать директорию worktrees:
     mkdir -p /workspace/.worktrees
     chmod 755 /workspace/.worktrees
     # Убедиться что .worktrees/ в .gitignore

4.2. Настроить доступ к репозиториям:
     ├── Вариант A (HTTPS):
     │   ├── Создать Personal Access Token
     │   ├── Сохранить в n8n credentials
     │   └── URL: https://<token>@github.com/org/repo.git
     └── Вариант B (SSH):
         ├── Сгенерировать SSH key для n8n контейнера
         ├── Добавить public key в Git provider
         ├── Сохранить private key в n8n credentials
         └── URL: git@github.com:org/repo.git

4.3. Настроить git config для агентов:
     git config --global user.name "AI Dev Team"
     git config --global user.email "ai-dev-team@plane.local"

4.4. Зарегистрировать проекты:
     └── /workspace/config/projects.yaml (секция 8.3)
         Для каждого проекта указать:
         - id, name
         - plane_project_id
         - git_url
         - default_branch
```

**Шаг 5. Настройка Telegram бота**

```
5.1. Создать бота через @BotFather:
     ├── /newbot → имя бота
     ├── Сохранить токен
     └── /setdescription → описание бота

5.2. Настроить webhook в n8n:
     ├── URL: https://<n8n-host>/webhook/telegram
     ├── Метод: POST
     └── Настроить Telegram node в workflow telegram-bot.json

5.3. Узнать Chat ID:
     ├── Написать боту /start
     ├── Проверить в n8n logs или через
       curl https://api.telegram.org/bot<token>/getUpdates
     └── Сохранить Chat ID в n8n credentials

5.4. Настроить команды бота через @BotFather:
     ├── /newcommand → task
     ├── /newcommand → approve
     ├── /newcommand → retry
     ├── /newcommand → skip
     ├── /newcommand → override
     ├── /newcommand → status
     ├── /newcommand → cancel
     └── /newcommand → assign
```

**Шаг 6. Создание конфигурационных файлов**

```
/workspace/config/
├── plane.yaml               # { api_url, api_token, webhook_secret }
├── n8n.yaml                 # { api_url, api_key }
├── opencode.yaml            # { server_url, server_username, server_password }
├── git.yaml                 # { provider, api_url, auth_method, token }
├── telegram.yaml            # { bot_token, chat_id }
└── projects.yaml            # [{ id, name, plane_project_id, git_url, default_branch }]

.opencode/agents/            # Агенты (нативные конфиги OpenCode)
├── pm.md                    # Product Manager
├── tl.md                    # Tech Lead  
├── dev.md                   # Developer
├── cr.md                    # Code Reviewer
└── qa.md                    # QA Tester
```

**Шаг 7. End-to-end валидация**

```
7.1. Создать тестовый тикет в Plane:
     Title: [Feature] Добавить авторизацию через Google OAuth
     Description: "Хочу чтобы пользователи могли логиниться через Google"

7.2. Проверить прохождение пайплайна:
     ├── PM: тикет переместился в Spec Writing, появился комментарий с вопросами
     ├── PM: после ответа — spec.md в комментарии, тикет в Spec Review
     ├── User: /approve → тикет в Planning
     ├── TL: появился architecture.md, созданы sub-issues,
     │        родительский тикет: blocked by SUB-001, SUB-002, ...
     │        все sub-issues в Backlog
     ├── n8n: перемещает sub-issues в Development, Dev начинает TDD
     ├── Dev: для каждого sub-issue создан PR с TDD коммитами,
     │        sub-issue перемещён в Review
     ├── CR: PR получил review (approve или comments)
     ├── QA: test report в комментарии
     ├── CR + QA passed → sub-issue в Done
     ├── Все sub-issues в Done → родительский тикет разблокирован → Done
     └── Нотификация в Telegram "Task completed: ISSUE-42"

7.3. Проверить обработку ошибок:
     ├── Создать тикет с неоднозначным описанием → PM задаёт вопросы
     ├── Проверить timeout → агент должен retry
     ├── Проверить /retry команду → перезапуск этапа

7.4. Проверить Telegram бота:
     ├── /task "Добавить кнопку logout" → тикет создан в Plane
     ├── /status <issue-id> → статус получен
     └── Нотификации приходят при смене этапов
```

---

## 9. Ключевые ограничения и риски

### 9.1 Ограничения текущего дизайна

1. **Stateless агенты** — каждый вызов OpenCode заново. Контекст задачи передаётся через Plane комментарии и входные параметры n8n. Большие задачи могут требовать разбиения контекста.

2. **Один агент на этап** — нет параллельных разработчиков в рамках одного sub-issue. Для ускорения нужно разбивать на больше подзадач.

3. **Ручной approve спеки** — пользователь должен явно написать `/approve`, иначе пайплайн стоит. Можно добавить авто-approve для простых задач в будущем.

4. **Нет обучения на ошибках** — агенты не накапливают опыт между задачами. Каждый вызов независим.

### 9.2 Потенциальные риски

| Риск | Вероятность | Влияние | Митигация |
|---|---|---|---|
| Агент генерирует нерабочий код | Средняя | Высокое | TDD + CR + QA тройной барьер |
| Разрастание контекста | Средняя | Среднее | Ограничение размера sub-issues, пагинация контекста |
| Конфликты в параллельных sub-issues | Низкая | Высокое | TL проектирует независимые sub-issues, Git разрешает конфликты |
| Перегрузка пользователя нотификациями | Средняя | Среднее | Batch-нотификации, настраиваемый уровень |
| OpenCode недоступен | Низкая | Критическое | Retry + healthcheck + эскалация |
| Утечка секретов в код агента | Низкая | Критическое | CR чек-лист, credentials store, git-secrets |

---

## 10. Дальнейшее развитие

Функции для следующих итераций:
- Авто-approve спеки для простых/повторяющихся задач
- Накопление контекста проекта в векторной базе (RAG)
- Параллельные разработчики на один sub-issue
- CI/CD пайплайны после merge (деплой в staging)
- Метрики производительности команды агентов
- Автоматическое ретро после завершения проекта
- Интеграция с мониторингом продакшена (Sentry, Datadog) для авто-создания баг-репортов
