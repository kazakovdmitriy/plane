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
| Результат | Проектный документ (без реализации) |

### 1.3 Границы системы

**Входит в scope:**
- Архитектура команды AI-агентов и их роли
- Модель оркестрации через n8n
- Схема интеграций (Plane API, Git API, OpenCode API, Telegram)
- Развёртывание и конфигурация

**Не входит в scope:**
- Реализация n8n workflows
- Написание system-промптов агентов
- Настройка production-окружения

---

## 2. Состав команды и роли

### 2.1 Роли агентов

| # | Роль | ID | Зона ответственности |
|---|---|---|---|
| 1 | PM / Аналитик | `@agent-pm` | Принимает тикет, уточняет требования, пишет spec.md, ждёт approve |
| 2 | Tech Lead | `@agent-tl` | Архитектурное проектирование, декомпозиция на подзадачи, создание Plane sub-issues |
| 3 | Developer | `@agent-dev` | Реализация через TDD (Red → Green → Refactor), работа в изолированном git-worktree |
| 4 | Code Reviewer | `@agent-cr` | Ревью PR: код-стайл, архитектура, безопасность, покрытие тестами |
| 5 | QA / Tester | `@agent-qa` | Запуск тестов, edge-case анализ, баг-репорты. Работает параллельно с CR |

### 2.2 Модель взаимодействия

```
PM ──[spec approved]──→ TL ──[subtasks created]──→ DEV
                                                      ├──→ CR (параллельно)
                                                      └──→ QA (параллельно)
```

### 2.3 Доступные инструменты по ролям

| Роль | Read | Write | Edit | Bash | Glob | Grep | WebFetch |
|---|---|---|---|---|---|---|---|
| PM | + | + (spec) | - | - | + | + | + |
| TL | + | + (plan) | - | + (readonly) | + | + | - |
| Dev | + | + | + | + | + | + | - |
| CR | + | - | - | + (readonly) | + | + | - |
| QA | + | - | - | + (тесты) | + | + | - |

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
│  TL Agent    │  Читает spec → архитектура → декомпозиция
│              │  Выход: architecture.md + Plane sub-issues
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
│                  CR passed + QA passed = done        │
└──────────────────────────────────────────────────────┘
       │ Все sub-issues done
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

### 3.4 Протокол взаимодействия агент ↔ n8n

Каждый агент — stateless вызов OpenCode. Состояние хранится в Plane (labels, comments). n8n передаёт агенту только нужный контекст:

```json
// Agent Input
{
  "role": "developer",
  "task": { "sub_issue": "..." },
  "context": {
    "spec_url": "https://plane.example.com/issues/ISSUE-42#comment-1",
    "architecture_url": "https://plane.example.com/issues/ISSUE-42#comment-2",
    "repo_url": "git@github.com:org/alpha.git",
    "worktree_path": "/workspace/.worktrees/alpha-ISSUE-42/",
    "branch": "issue-42-add-auth"
  }
}

// Agent Output
{
  "status": "success" | "needs_clarification" | "blocked" | "error",
  "comment": "...",
  "artifacts": ["pr_url"],
  "next_action": "approve" | "continue" | "retry"
}
```

---

## 4. Интеграции

### 4.1 Plane API — источник истины

```
Тикет (Issue):
├── title, description        ← создаётся пользователем или Telegram ботом
├── labels (stage:*):         ← проставляет n8n на каждом этапе
│   ├── stage:spec            ← PM в работе
│   ├── stage:spec_ready      ← Spec готов, ждёт approve
│   ├── stage:planning        ← TL проектирует
│   ├── stage:planning_done   ← Sub-issues созданы
│   ├── stage:development     ← Dev в работе
│   ├── stage:review_ready    ← PR создан, ждёт CR
│   ├── stage:testing         ← QA в работе
│   └── stage:done            ← Завершено
├── labels (blocked:*):
│   ├── blocked:needs_input   ← Ждёт ответа пользователя
│   └── blocked:external      ← Внешняя ошибка
├── comments:
│   ├── spec.md (PM)          ← markdown-комментарий
│   ├── architecture.md (TL)
│   ├── progress updates (DEV)
│   ├── review notes (CR)
│   ├── test results (QA)
│   ├── /approve, /retry      ← команды пользователя
│   └── уточняющие вопросы    ← диалог агент ↔ пользователь
├── sub_issues                ← TL создаёт, n8n читает для запуска
├── attachments               ← логи, diff-ы, скриншоты
└── states: Backlog → Ready → In Progress → In Review → Done
```

**Webhook-и:**
- `issue.create` → запуск пайплайна
- `issue.comment.create` → проверка на `/approve`, `/retry`
- `issue.update` → отслеживание смены статуса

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

### 4.4 OpenCode API

```
n8n → HTTP → OpenCode Server:
├── endpoint: POST /api/execute
├── payload:
│   ├── system_prompt:  (зависит от роли агента)
│   ├── task:           (конкретное задание)
│   ├── context:        (ссылки на spec, architecture, sub-task)
│   ├── workspace:      (путь к worktree)
│   └── tools:          (разрешённые инструменты)
├── response:
│   ├── output:         (текст/код результат)
│   ├── artifacts:      (созданные файлы)
│   └── exit_code
└── timeout: настраивается на роль (20-45 мин)
```

---

## 5. Детализация работы агентов

### 5.1 PM Agent — аналитик требований

```
Вход:  тикет Plane (title + description)
Выход: spec.md в комментарии, label → stage:spec_ready

Алгоритм:
1. Читает тикет, собирает контекст проекта (README, docs/, код)
2. Если требования неясны:
   ├── Формулирует 1-3 конкретных вопроса
   ├── Оставляет комментарий в Plane с вопросами
   └── n8n: label → blocked:needs_input, нотификация в Telegram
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
7. n8n: label → stage:spec_ready, нотификация "Spec ready for review"

Ограничения:
- Не более 3 вопросов за раз
- Не пишет код
- Спека на русском языке
```

### 5.2 Tech Lead Agent — архитектор

```
Вход:  spec.md из предыдущего этапа
Выход: architecture.md + Plane sub-issues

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
   └── label = stage:development

4. Постит architecture.md в комментарий
5. n8n: label → stage:planning_done → запускает sub-issues

Ограничения:
- Не пишет код реализации
- Учитывает существующую архитектуру проекта
- Sub-issues должны быть независимыми где возможно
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
└── n8n: label → stage:review_ready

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
│                → n8n: label → stage:testing (если QA ещё не начал)
├── PASS+NOTE:   approve с неблокирующими замечаниями
└── FAIL:        Запрос изменений, комментарии к конкретным строкам
                → n8n: label → stage:development, Dev исправляет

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
   │         → n8n: label → stage:testing_done
   ├── FAIL: детальный отчёт с трассировкой
   │         → n8n: label → stage:development, Dev исправляет
   └── BUG:  баг не покрытый тестами
            → создаёт баг-репорт в Plane (новый тикет, parent=исходный)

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

### 8.1 Архитектура развёртывания

```
┌─────────────────────────────────────────────────────────┐
│                     Инфраструктура                       │
│                                                          │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌─────────┐ │
│  │  Plane   │  │  n8n     │  │ OpenCode │  │   Git   │ │
│  │ (Docker) │  │ (Docker) │  │  Server  │  │ Server  │ │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬────┘ │
│       │              │              │              │     │
│       └──────────────┼──────────────┼──────────────┘     │
│                      │              │                    │
│               ┌──────┴──────────────┴──────┐             │
│               │       n8n (оркестратор)    │             │
│               └──────────────┬─────────────┘             │
│                              │                           │
│  ┌───────────────────────────┼───────────────────────┐   │
│  │              /workspace/.worktrees/                │   │
│  │  ├── alpha-ISSUE-42/       ← изолированные        │   │
│  │  ├── beta-ISSUE-15/           git-worktrees        │   │
│  │  └── ...                                          │   │
│  └───────────────────────────────────────────────────┘   │
│                                                          │
│  ┌───────────────────────────────────────────────────┐   │
│  │              Telegram @plane_dev_bot               │   │
│  └───────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────┘
```

### 8.2 Структура конфигурационных файлов

```
config/
├── plane.yaml              # Plane API токены, webhook secret
├── n8n.yaml                # n8n API endpoint, auth
├── opencode.yaml           # OpenCode server URL, агент-токены
├── git.yaml                # Git провайдер, токены
├── telegram.yaml           # Bot токен, chat IDs
├── projects.yaml           # Реестр проектов
├── agents.yaml             # Конфигурация агентов
└── prompts/                # System-промпты ролей
    ├── pm.system.md
    ├── tl.system.md
    ├── dev.system.md
    ├── cr.system.md
    └── qa.system.md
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

### 8.4 Конфигурация агентов (`agents.yaml`)

```yaml
agents:
  pm:
    role: "product-manager"
    timeout_min: 20
    max_retries: 3
    tools: [Read, Glob, Grep, WebFetch, Write]
    model: "deepseek-v4-pro"

  tl:
    role: "tech-lead"
    timeout_min: 25
    max_retries: 3
    tools: [Read, Glob, Grep, Write, Bash]
    bash_restricted: true
    model: "deepseek-v4-pro"

  dev:
    role: "developer"
    timeout_min: 45
    max_retries: 2
    max_review_cycles: 3
    tdd_enforced: true
    tools: [Read, Write, Edit, Bash, Glob, Grep]
    model: "deepseek-v4-pro"

  cr:
    role: "code-reviewer"
    timeout_min: 20
    max_retries: 2
    tools: [Read, Glob, Grep, Bash]
    bash_restricted: true
    model: "deepseek-v4-pro"

  qa:
    role: "qa-tester"
    timeout_min: 30
    max_retries: 2
    tools: [Read, Glob, Grep, Bash]
    model: "deepseek-v4-pro"
```

### 8.5 System-промпты (ключевые фрагменты)

**PM Agent** (`prompts/pm.system.md`):

```markdown
## Роль
Ты — Senior Product Manager в команде AI-агентов. Проект: {project_name}.
Превращаешь поверхностное описание задачи в spec-документ.

## Процесс
1. Изучи тикет и кодовую базу проекта (README, docs/, код)
2. Если требования неясны — задай КОНКРЕТНЫЕ вопросы комментарием
   в Plane. Не гадай. Не додумывай.
3. Когда всё понятно — напиши spec.md по шаблону {spec_template}
4. Опубликуй spec комментарием и запроси approve

## Правила
- Не пиши код
- Не более 3 вопросов за раз
- Пиши spec на русском языке
- Будь лаконичен
```

**Developer Agent** (`prompts/dev.system.md`):

```markdown
## Роль
Ты — Senior Developer. Реализуешь задачи строго по TDD.

## ЖЁСТКИЙ TDD ЦИКЛ
НЕЛЬЗЯ писать код реализации до теста:

1. RED   → написать падающий тест. Запустить. Должен быть красный.
2. GREEN → написать МИНИМАЛЬНЫЙ код чтоб тест прошёл. Запустить. Зелёный.
3. REFACTOR → улучшить код не ломая тесты. Запустить. Зелёный.
4. COMMIT → осмысленный коммит. Повторить.

## Правила
- Изучи существующие тесты, используй тот же фреймворк
- Следуй код-стайлу проекта
- Не коммить если lint/typecheck не прошёл
- Не добавляй комментарии в код без явной необходимости
- Работаешь в изолированном worktree: {worktree_path}
- Ветка: {branch_name}
```

**Code Reviewer Agent** (`prompts/cr.system.md`):

```markdown
## Роль
Ты — Senior Code Reviewer. Ревьюишь PR.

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
- PASS: approve PR
- PASS+NOTE: approve с неблокирующими замечаниями
- FAIL: Запрос изменений с указанием строк

## Правила
- Аргументируй каждое замечание
- Не блокируй из-за субъективных предпочтений
```

**QA Agent** (`prompts/qa.system.md`):

```markdown
## Роль
Ты — QA Engineer. Проверяешь feature-ветку.

## Процесс
1. Запусти test suite — должно быть зелёным
2. Запусти lint и typecheck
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
- BUG: баг не покрытый тестами → баг-репорт в Plane

## Правила
- НЕ исправляешь код. Только находишь проблемы.
- Не дублируй работу CR: CR проверяет код, ты — поведение.
```

### 8.6 Схема данных Plane

```
Project:
├── Labels (этапы):
│   stage:spec, stage:spec_ready, stage:planning, stage:planning_done,
│   stage:development, stage:review_ready, stage:testing, stage:done
├── Labels (блокировки):
│   blocked:needs_input, blocked:external
├── Labels (приоритет эскалации):
│   priority:critical
├── States:
│   Backlog → Ready → In Progress → In Review → Done
└── Issue Template:
    Title: [Feature] / [Bug] / [Refactor] <описание>
    Description: свободный текст
```

### 8.7 Порядок первоначальной настройки

```
Шаг 1. Docker Compose
        ├── Plane (уже развёрнут)
        ├── n8n (новый контейнер)
        └── OpenCode Server (уже развёрнут)

Шаг 2. Настройка Plane
        ├── Создать labels (stage:*, blocked:*)
        ├── Создать states (Backlog → Done)
        ├── Настроить webhooks → n8n URL
        └── Создать API токен для n8n

Шаг 3. Импорт n8n workflows
        ├── Импортировать 8 workflow-файлов
        ├── Настроить credentials (Plane, Git, OpenCode, Telegram)
        └── Активировать webhook-триггеры

Шаг 4. Конфигурация OpenCode
        ├── Развернуть system-промпты
        └── Проверить доступность API

Шаг 5. Настройка Git
        ├── Настроить deploy key / токен
        └── Убедиться что /workspace/.worktrees/ доступен

Шаг 6. Регистрация Telegram бота
        ├── @BotFather → получить токен
        ├── Настроить webhook на n8n
        └── Подключить chat ID пользователя

Шаг 7. End-to-end валидация
        ├── Создать тестовый тикет в Plane
        └── Проследить прохождение всего пайплайна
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
