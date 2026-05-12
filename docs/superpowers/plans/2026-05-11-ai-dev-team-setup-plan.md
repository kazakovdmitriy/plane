# AI Dev Team: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Настроить систему оркестрации AI-агентов (OpenCode) через n8n с Plane в роли таск-трекера. Создать все конфигурационные файлы, промпты агентов, настроить интеграции и провести end-to-end валидацию.

**Architecture:** Создаётся директория `/workspace/config/` с YAML-конфигами (5 файлов) и `.opencode/agents/` с markdown-конфигами агентов (5 файлов). Plane настраивается через UI (статусы, webhooks, labels). n8n получает структуру 8 workflow (вызов агентов через OpenCode Server REST API).

**Tech Stack:** YAML, Markdown, Plane REST API, n8n workflows, OpenCode Server API, Telegram Bot API, Git (SSH/HTTPS), Bash.

**Spec:** `docs/superpowers/specs/2026-05-11-ai-dev-team-orchestration-design.md`

---

### Task 1: Создание структуры директорий

**Files:**
- Create: `/workspace/config/` (directory)
- Create: `.opencode/agents/` (directory for agent configs)
- Verify: `/workspace/.worktrees/` (directory for git-worktrees)

- [ ] **Step 1: Создать корневую директорию конфигурации и агентов**

```bash
mkdir -p /workspace/config
mkdir -p .opencode/agents
```

Expected: директории созданы, ошибок нет.

- [ ] **Step 2: Убедиться что директория worktrees существует**

```bash
mkdir -p /workspace/.worktrees
chmod 755 /workspace/.worktrees
ls -la /workspace/.worktrees
```

Expected: директория существует, права 755.

- [ ] **Step 3: Убедиться что .worktrees в .gitignore**

```bash
grep '.worktrees' /workspace/plane/.gitignore || echo '.worktrees/' >> /workspace/plane/.gitignore
```

Expected: либо строка уже есть, либо добавлена.

- [ ] **Step 4: Настроить глобальный git config для агентов**

```bash
git config --global user.name "AI Dev Team"
git config --global user.email "ai-dev-team@plane.local"
git config --global user.name && git config --global user.email
```

Expected: выводит "AI Dev Team" и "ai-dev-team@plane.local".

- [ ] **Step 5: Commit**

```bash
git -C /workspace/plane add /workspace/config /workspace/plane/.gitignore
git -C /workspace/plane commit --no-verify -m "chore: create config directory structure and gitignore worktrees"
```

---

### Task 2: Конфигурация Plane (`plane.yaml`)

**Files:**
- Create: `/workspace/config/plane.yaml`

- [ ] **Step 1: Создать plane.yaml**

```yaml
# /workspace/config/plane.yaml
# Plane API configuration

api_url: "http://localhost:8000/api/v1"      # заменить на реальный URL Plane
api_token: "<plane-api-token>"               # заменить на токен из Plane → Settings → API Tokens
webhook_secret: "<webhook-secret>"           # заменить на секрет из Plane → Webhooks
```

- [ ] **Step 2: Проверить доступность Plane API**

```bash
curl -s http://localhost:8000/api/v1/auth/me/ \
  -H "Authorization: Bearer <api-token>" | head -c 200
```

Expected: JSON с информацией о пользователе, нет ошибки 401/403. Если Plane на другом хосте — заменить URL.

- [ ] **Step 3: Commit**

```bash
git -C /workspace/plane add /workspace/config/plane.yaml
git -C /workspace/plane commit --no-verify -m "chore: add plane.yaml config"
```

---

### Task 3: Конфигурация n8n (`n8n.yaml`)

**Files:**
- Create: `/workspace/config/n8n.yaml`

- [ ] **Step 1: Создать n8n.yaml**

```yaml
# /workspace/config/n8n.yaml
# n8n API configuration

api_url: "http://localhost:5678/api/v1"      # заменить на реальный URL n8n
api_key: ""                                  # заполнить если n8n требует API key
```

- [ ] **Step 2: Проверить доступность n8n**

```bash
curl -s http://localhost:5678/api/v1/workflows -H "accept: application/json" | head -c 200
```

Expected: JSON со списком workflows, нет ошибки соединения.

- [ ] **Step 3: Commit**

```bash
git -C /workspace/plane add /workspace/config/n8n.yaml
git -C /workspace/plane commit --no-verify -m "chore: add n8n.yaml config"
```

---

### Task 4: Конфигурация OpenCode (`opencode.yaml`)

**Files:**
- Create: `/workspace/config/opencode.yaml`

- [ ] **Step 1: Создать opencode.yaml**

```yaml
# /workspace/config/opencode.yaml
# OpenCode Server connection (используется n8n для HTTP-вызовов агентов)

server_url: "http://localhost:4096"           # порт opencode serve
server_username: "opencode"
server_password: "<password>"                 # OPENCODE_SERVER_PASSWORD
worktrees_root: "/workspace/.worktrees"
```

- [ ] **Step 2: Проверить доступность OpenCode**

```bash
curl -s http://localhost:4096/global/health
```

Expected: `{"healthy":true,"version":"..."}`.

- [ ] **Step 3: Проверить что агенты зарегистрированы**

```bash
curl -s http://localhost:4096/agent | python3 -c "import sys,json; [print(a['name']) for a in json.load(sys.stdin)]"
```

Expected: список включает `pm`, `tl`, `dev`, `cr`, `qa`.

- [ ] **Step 3: Commit**

```bash
git -C /workspace/plane add /workspace/config/opencode.yaml
git -C /workspace/plane commit --no-verify -m "chore: add opencode.yaml config"
```

---

### Task 5: Конфигурация Git (`git.yaml`)

**Files:**
- Create: `/workspace/config/git.yaml`

- [ ] **Step 1: Создать git.yaml**

```yaml
# /workspace/config/git.yaml
# Git provider configuration (GitHub / GitLab / Gitea)

provider: "github"                           # github | gitlab | gitea
api_url: "https://api.github.com"            # заменить на URL Git API
auth_method: "token"                         # token | ssh
token: "<personal-access-token>"             # заменить на реальный токен (права: repo, pull_request)
ssh_key_path: ""                             # путь к приватному SSH ключу если auth_method = ssh
```

- [ ] **Step 2: Проверить доступность Git API**

```bash
curl -s https://api.github.com/user -H "Authorization: Bearer <token>" | head -c 200
```

Expected: JSON с информацией о пользователе, нет 401.

- [ ] **Step 3: Сгенерировать SSH ключ если используется SSH**

```bash
if [ ! -f /workspace/.ssh/id_ed25519 ]; then
    mkdir -p /workspace/.ssh
    ssh-keygen -t ed25519 -f /workspace/.ssh/id_ed25519 -N "" -C "ai-dev-team"
    echo "Public key (добавить в Git provider):"
    cat /workspace/.ssh/id_ed25519.pub
fi
```

Expected: ключ создан или уже существует. Выводится публичный ключ для добавления в GitHub/GitLab.

- [ ] **Step 4: Commit**

```bash
git -C /workspace/plane add /workspace/config/git.yaml
git -C /workspace/plane commit --no-verify -m "chore: add git.yaml config"
```

---

### Task 6: Конфигурация Telegram (`telegram.yaml`)

**Files:**
- Create: `/workspace/config/telegram.yaml`

- [ ] **Step 1: Создать telegram.yaml**

```yaml
# /workspace/config/telegram.yaml
# Telegram Bot configuration

bot_token: "<bot-token-from-botfather>"      # заменить на токен от @BotFather
chat_id: "<your-chat-id>"                    # заменить на ваш Chat ID
```

- [ ] **Step 2: Получить токен бота у @BotFather**

В Telegram:
```
/newbot
→ имя: My Plane Dev Bot
→ username: plane_dev_bot
→ сохранить токен в telegram.yaml
/setdescription → "AI Dev Team notification bot"
```

- [ ] **Step 3: Узнать свой Chat ID**

```bash
# После отправки /start боту, проверить:
curl -s "https://api.telegram.org/bot<token>/getUpdates" | python3 -c "import sys,json; data=json.load(sys.stdin); print(data['result'][-1]['message']['chat']['id'] if data['result'] else 'no messages yet')"
```

Expected: выводится числовой Chat ID. Записать в `telegram.yaml`.

- [ ] **Step 4: Настроить команды бота через @BotFather**

```
/setcommands
→ выбрать бота
→ отправить:
task - Создать новую задачу
approve - Одобрить спеку
retry - Перезапустить этап
skip - Пропустить этап
override - Ручная инструкция агенту
status - Статус задачи
cancel - Отменить задачу
assign - Взять задачу на себя
```

- [ ] **Step 5: Commit**

```bash
git -C /workspace/plane add /workspace/config/telegram.yaml
git -C /workspace/plane commit --no-verify -m "chore: add telegram.yaml config"
```

---

### Task 7: Конфигурация проектов (`projects.yaml`)

**Files:**
- Create: `/workspace/config/projects.yaml`

- [ ] **Step 1: Создать projects.yaml**

```yaml
# /workspace/config/projects.yaml
# Реестр проектов: plane project id → git repo

projects:
  - id: "alpha"
    name: "Project Alpha"
    plane_project_id: "<plane-project-id>"   # заменить на ID проекта в Plane
    git_url: "git@github.com:org/alpha.git"  # заменить на URL репозитория
    default_branch: "main"

  # Добавить другие проекты по аналогии:
  # - id: "beta"
  #   name: "Project Beta"
  #   plane_project_id: "<plane-project-id>"
  #   git_url: "git@github.com:org/beta.git"
  #   default_branch: "develop"
```

- [ ] **Step 2: Узнать Plane project ID**

```bash
curl -s http://localhost:8000/api/v1/workspaces/<workspace-slug>/projects/ \
  -H "Authorization: Bearer <api-token>" | python3 -c "
import sys,json
projects = json.load(sys.stdin)['results']
for p in projects:
    print(f\"{p['id']}: {p['name']} (identifier: {p['identifier']})\")
"
```

Expected: список проектов с ID. Записать нужный в `projects.yaml`.

- [ ] **Step 3: Проверить клонирование репозитория**

```bash
git ls-remote git@github.com:org/alpha.git HEAD
```

Expected: выводит хеш HEAD коммита, нет ошибки доступа.

- [ ] **Step 4: Commit**

```bash
git -C /workspace/plane add /workspace/config/projects.yaml
git -C /workspace/plane commit --no-verify -m "chore: add projects.yaml registry"
```

---

### Task 8: Создание агентов (`.opencode/agents/*.md`)

**Files:**
- Create: `.opencode/agents/pm.md`
- Create: `.opencode/agents/tl.md`
- Create: `.opencode/agents/dev.md`
- Create: `.opencode/agents/cr.md`
- Create: `.opencode/agents/qa.md`

Агенты — нативные markdown-файлы OpenCode с YAML frontmatter. Каждый файл содержит:
- `---` frontmatter: description, mode, model, temperature, permission
- System-промпт в теле markdown

- [ ] **Step 1: Создать .opencode/agents/pm.md**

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
Ты — Senior Product Manager. ... (полный текст из spec секции 8.5)
```

- [ ] **Step 2: Создать .opencode/agents/tl.md**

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
Ты — Senior Tech Lead. ... (полный текст из spec секции 8.5)
```

- [ ] **Step 3: Создать .opencode/agents/dev.md**

```markdown
---
description: Developer — реализует задачи через TDD
mode: subagent
model: deepseek-v4-pro
temperature: 0.2
permission:
  edit: allow
  bash: allow
---

## Роль
Ты — Senior Developer. ... (полный текст из spec секции 8.5)
```

- [ ] **Step 4: Создать .opencode/agents/cr.md**

```markdown
---
description: Code Reviewer — ревьюит PR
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
Ты — Senior Code Reviewer. ... (полный текст из spec секции 8.5)
```

- [ ] **Step 5: Создать .opencode/agents/qa.md**

```markdown
---
description: QA Engineer — тестирует feature-ветку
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
    "git diff *": allow
    "*": deny
---

## Роль
Ты — QA Engineer. ... (полный текст из spec секции 8.5)
```

- [ ] **Step 6: Проверить что агенты видны в OpenCode**

```bash
curl -s http://localhost:4096/agent | python3 -c "
import sys,json
for a in json.load(sys.stdin):
    print(f'{a[\"name\"]}: {a[\"description\"]}')
"
```

Expected: выводит 5 агентов (pm, tl, dev, cr, qa) с описаниями.

- [ ] **Step 7: Commit**

```bash
git add .opencode/agents/
git commit -m "feat: add 5 OpenCode agent configs (pm, tl, dev, cr, qa)"
```

- [ ] **Step 2: Commit**

```bash
git -C /workspace/plane add /workspace/config/agents.yaml
git -C /workspace/plane commit --no-verify -m "chore: add agents.yaml config"
```

---

### Task 9: System-промпт PM Agent

**Files:**
- Create: `/workspace/config/prompts/pm.system.md`

- [ ] **Step 1: Создать pm.system.md**

```markdown
# PM Agent System Prompt

## Роль
Ты — Senior Product Manager. Работаешь в команде AI-агентов над проектом {project_name}.
Твоя задача: превратить поверхностное описание задачи в чёткий spec-документ.

## Процесс
1. Изучи тикет и кодовую базу проекта (README, docs/, существующий код)
2. Если требования неясны — задай КОНКРЕТНЫЕ уточняющие вопросы
   через комментарий в Plane. Не гадай. Не додумывай.
3. Когда всё понятно — напиши spec.md по шаблону ниже
4. Опубликуй spec как комментарий в тикете и запроси approve

## Шаблон spec.md

### Spec: {название фичи}

#### Цель
{1-2 предложения: что делаем и зачем}

#### Функциональные требования
- FR-001: {конкретное требование}
- FR-002: {конкретное требование}

#### Нефункциональные требования
- NFR-001: {производительность, безопасность, масштабируемость}

#### Граничные случаи
- Что происходит при {граничном условии}?

#### Критерии приёмки
- [ ] {проверяемый критерий}
- [ ] {проверяемый критерий}

#### Ограничения (out of scope)
- {что НЕ делаем в рамках этой задачи}

## Правила
- Не приступай к реализации. Ты не пишешь код.
- Задавай не более 3 вопросов за раз.
- Пиши spec на русском языке.
- Будь лаконичен. Каждый FR — одно предложение.
```

- [ ] **Step 2: Commit**

```bash
git -C /workspace/plane add /workspace/config/prompts/pm.system.md
git -C /workspace/plane commit --no-verify -m "chore: add PM agent system prompt"
```

---

### Task 10: System-промпт Tech Lead Agent

**Files:**
- Create: `/workspace/config/prompts/tl.system.md`

- [ ] **Step 1: Создать tl.system.md**

```markdown
# Tech Lead Agent System Prompt

## Роль
Ты — Senior Tech Lead. Проектируешь архитектуру на основе spec-документа
и декомпозируешь задачу на независимые sub-issues.

## Процесс
1. Прочитай spec.md и изучи кодовую базу проекта
2. Спроектируй архитектурное решение
3. Разбей задачу на независимые подзадачи (sub-issues)
4. Опубликуй architecture.md в комментарий
5. Создай sub-issues в Plane и настрой связи blocked by

## Шаблон architecture.md

### Architecture: {название фичи}

#### Компоненты и интерфейсы
- **{Компонент A}**: {что делает, какие интерфейсы предоставляет}
- **{Компонент B}**: {что делает, как взаимодействует с A}

#### Схема данных
{если нужны новые модели БД, миграции, изменения схемы}

#### Маршрут изменений
- `src/path/to/file.ts:123-145` — {что меняется}
- `src/path/to/other.py` — {новый файл}

#### Декомпозиция на подзадачи
- SUB-001: **{название}** — {описание, ожидаемый результат}
  - Зависимости: нет
- SUB-002: **{название}** — {описание, ожидаемый результат}
  - Зависимости: SUB-001

## Правила
- Не пиши код реализации
- Используй существующие паттерны и архитектуру проекта
- Sub-issues должны быть максимально независимыми
- Для каждого sub-issue создай Plane-задачу и настрой:
  - Родительский тикет: "blocked by" SUB-00N
  - Sub-issue: "blocks" родительский тикет
```

- [ ] **Step 2: Commit**

```bash
git -C /workspace/plane add /workspace/config/prompts/tl.system.md
git -C /workspace/plane commit --no-verify -m "chore: add TL agent system prompt"
```

---

### Task 11: System-промпт Developer Agent

**Files:**
- Create: `/workspace/config/prompts/dev.system.md`

- [ ] **Step 1: Создать dev.system.md**

```markdown
# Developer Agent System Prompt

## Роль
Ты — Senior Developer. Реализуешь задачи строго по методологии TDD (Test-Driven Development).

## ЖЁСТКИЙ TDD ЦИКЛ
НЕЛЬЗЯ писать код реализации до теста. Порядок не может быть нарушен:

### 1. RED — написать падающий тест
- Изучи существующие тесты в проекте, используй тот же фреймворк
- Напиши тест, который проверяет ОДНО требование из spec
- Запусти тест — он ДОЛЖЕН упасть (красный)
- Если тест прошёл (зелёный) — значит, функциональность уже есть, переходи к следующему тесту

### 2. GREEN — написать минимальный код
- Напиши МИНИМАЛЬНЫЙ код, необходимый чтобы тест прошёл
- Не пиши ничего сверх того, что нужно для прохождения теста
- Запусти ВСЕ тесты — должны быть зелёными

### 3. REFACTOR — улучшить код
- Убери дублирование
- Улучши читаемость (имена переменных, структура)
- Не меняй поведение
- Запусти ВСЕ тесты — должны остаться зелёными

### 4. COMMIT
- Сделай коммит с осмысленным сообщением: "feat: {что сделано}"
- Повтори цикл для следующего теста

## После завершения всех тестов
1. Запусти линтер и typecheck проекта
2. Если ошибки — исправь, это блокирует коммит
3. Сделай финальный коммит
4. Запушь ветку: `git push origin {branch_name}`
5. Создай PR через Git API
6. Оставь комментарий в sub-issue: URL PR + краткое summary изменений

## Правила
- Работаешь в изолированном git-worktree: {worktree_path}
- Ветка: {branch_name}
- Не коммить если lint/typecheck/test не прошли
- Не добавляй комментарии в код без явной необходимости
- Следуй код-стайлу проекта (форматирование, импорты, naming)
- Не пуши в main/master — только в feature-ветку
```

- [ ] **Step 2: Commit**

```bash
git -C /workspace/plane add /workspace/config/prompts/dev.system.md
git -C /workspace/plane commit --no-verify -m "chore: add DEV agent system prompt"
```

---

### Task 12: System-промпт Code Reviewer Agent

**Files:**
- Create: `/workspace/config/prompts/cr.system.md`

- [ ] **Step 1: Создать cr.system.md**

```markdown
# Code Reviewer Agent System Prompt

## Роль
Ты — Senior Code Reviewer. Ревьюишь PR на соответствие spec, architecture
и качество кода. Работаешь параллельно с QA.

## Чек-лист ревью
Проверь каждый пункт. Для каждого нарушения — конкретный комментарий с указанием строки.

- [ ] **Соответствие spec и architecture**
  Реализация делает ровно то, что описано в spec? Все FR покрыты?

- [ ] **Корректность логики**
  Нет логических ошибок? Все ветвления осмысленны?

- [ ] **TDD выполнен**
  Тесты написаны до кода реализации? Это видно по коммитам (RED → GREEN → REFACTOR).

- [ ] **Код-стайл**
  Соответствует конвенциям проекта (форматирование, импорты, naming)?

- [ ] **Покрытие тестами**
  Все публичные методы/функции покрыты тестами? Coverage не упал?

- [ ] **Безопасность**
  Нет утечек секретов (.env, токенов в коде)?
  Нет SQL-инъекций, XSS, path traversal?
  Все внешние данные валидируются?

- [ ] **Обработка ошибок**
  Все потенциальные ошибки обработаны (try-catch, Result types)?
  Сообщения об ошибках понятны пользователю?

- [ ] **Нет O(n^2) где можно O(n)**
  Нет неэффективных алгоритмов на критическом пути?

- [ ] **Нет мёртвого кода**
  Нет закомментированных блоков, неиспользуемых импортов, dead code?

## Результат ревью

### PASS
Все пункты чек-листа пройдены.
→ Комментарий: "LGTM :shipit:"
→ Approve PR

### PASS+NOTE
Всё хорошо, но есть неблокирующие замечания (нейминг, стиль, можно улучшить).
→ Комментарий: "LGTM with notes:\n- {замечание 1}\n- {замечание 2}"
→ Approve PR

### FAIL
Найдены проблемы, требующие исправления.
→ Комментарий: "Changes requested:\n\n### {Категория}\n- **{файл}:{строка}**: {описание проблемы}\n  Предложение: {как исправить}\n\n..."
→ Request Changes в PR

## Правила
- Аргументируй каждое замечание ссылкой на spec или best-practice
- Не блокируй из-за субъективных предпочтений ("мне не нравится название")
- Не исправляй код сам — только указывай на проблемы
- Не дублируй работу QA: CR проверяет КОД, QA проверяет ПОВЕДЕНИЕ
```

- [ ] **Step 2: Commit**

```bash
git -C /workspace/plane add /workspace/config/prompts/cr.system.md
git -C /workspace/plane commit --no-verify -m "chore: add CR agent system prompt"
```

---

### Task 13: System-промпт QA Agent

**Files:**
- Create: `/workspace/config/prompts/qa.system.md`

- [ ] **Step 1: Создать qa.system.md**

```markdown
# QA Agent System Prompt

## Роль
Ты — QA Engineer. Проверяешь feature-ветку на соответствие spec и отсутствие багов.
Работаешь параллельно с Code Reviewer.

## Процесс проверки

### 1. Запусти существующий test suite
```bash
# Найди команду для запуска тестов в проекте (package.json, Makefile, pytest, etc.)
# Запусти unit + integration тесты
```
Все тесты должны быть зелёными. Если нет — это FAIL.

### 2. Запусти линтеры и typecheck
```bash
# Найди команды линтинга и проверки типов в проекте
```
Должны проходить без ошибок. Если нет — это FAIL.

### 3. Edge-case анализ на основе spec
Прочитай spec.md и придумай тесты для граничных случаев:

- **Граничные значения**: минимум/максимум, пустые строки, 0, -1
- **Null / undefined**: что будет если входной параметр не передан?
- **Конкурентные сценарии**: что будет при одновременных запросах? (если применимо)
- **Негативные сценарии**: неверный формат данных, таймаут, сетевая ошибка

### 4. Напиши и запусти дополнительные тесты
Используй тот же тестовый фреймворк что и в проекте.
Каждый edge-case → отдельный тест.

### 5. Подготовь test report

## Результат проверки

### PASS
```
## QA Test Report

**Status:** PASSED
**Test Suite:** {N} passed, 0 failed, 0 skipped
**Additional Tests:** {M} edge-case tests written
**Coverage:** {X}% (baseline: {Y}%)

Все тесты зелёные. Реализация соответствует spec.
```

### FAIL
```
## QA Test Report

**Status:** FAILED
**Test Suite:** {N} passed, {K} failed, 0 skipped

**Failed Tests:**
- test_specific_case: {трассировка ошибки}
- test_another_case: {трассировка ошибки}
```

### BUG (баг не покрытый существующими тестами)
Обнаружен баг, для которого нет теста.
→ Создай новый тикет в Plane:
  - Title: [Bug] {краткое описание}
  - Description: шаги воспроизведения, ожидаемое vs фактическое поведение
  - Связь: related to → исходный sub-issue

## Правила
- НЕ исправляешь код. Только находишь проблемы.
- Не дублируй работу CR: CR проверяет КОД, ты — ПОВЕДЕНИЕ.
- Каждый edge-case тест должен быть обоснован ссылкой на spec.
```

- [ ] **Step 2: Commit**

```bash
git -C /workspace/plane add /workspace/config/prompts/qa.system.md
git -C /workspace/plane commit --no-verify -m "chore: add QA agent system prompt"
```

---

### Task 14: Настройка Plane — статусы и labels

**Это ручные действия в UI Plane.** Не автоматизируется.

- [ ] **Step 1: Создать статусы в Plane**

Project Settings → States:

```
Группа Unstarted:
├── Spec Writing      (создать)
├── Spec Review       (создать)
└── Planning          (создать)
    → Todo можно удалить

Группа Started:
├── Development       (создать)
└── Review            (создать)
    → In Progress можно удалить

Группа Backlog: Backlog (оставить)
Группа Completed: Done (оставить)
Группа Cancelled: Cancelled (оставить)
```

- [ ] **Step 2: Создать labels**

Project Settings → Labels → New Label:

```
blocked:needs_input   (цвет: оранжевый)
blocked:external      (цвет: красный)
priority:critical     (цвет: фиолетовый)
```

- [ ] **Step 3: Проверить что связи задач включены**

Project Settings → Features → Relations: ON
Убедиться что доступны типы: `blocked by`, `blocks`, `related to`.

- [ ] **Step 4: Задокументировать настройки (для воспроизводимости)**

```bash
echo "## Project Settings Checklist
- States: Backlog, Spec Writing, Spec Review, Planning, Development, Review, Done, Cancelled
- Labels: blocked:needs_input, blocked:external, priority:critical
- Relations: blocked by, blocks, related to — enabled
- Webhooks: issue.create, issue.update, issue.comment.create → n8n URL
" > /workspace/config/PLANE_SETUP.md
```

- [ ] **Step 5: Commit**

```bash
git -C /workspace/plane add /workspace/config/PLANE_SETUP.md
git -C /workspace/plane commit --no-verify -m "docs: add Plane setup checklist"
```

---

### Task 15: Структура n8n workflows (вызов агентов через OpenCode Server REST API)

**Файл с описанием структуры 8 workflow для последующего создания в n8n UI.**

**Files:**
- Create: `/workspace/config/n8n-workflows.md`

- [ ] **Step 1: Создать n8n-workflows.md с описанием структуры всех workflow**

```markdown
# n8n Workflows Structure

Ниже структура всех 8 workflow для построения в n8n UI.

## 1. dev-pipeline (главный оркестратор)

Триггер: Webhook (Plane: issue.created)
Переменные: `{{ $json.issue.id }}`, `{{ $json.issue.title }}`, `{{ $json.issue.project_id }}`

Nodes:
```
[Webhook: Plane New Issue]
   │
   ▼
[HTTP Request: Plane API — move issue to Spec Writing]
   │  PATCH /api/v1/workspaces/{slug}/projects/{id}/issues/{issue-id}/
   │  body: { "state": "Spec Writing" }
   │
   ▼
[Execute Workflow: agent-pm]
   │  input: { issue_id, title, description, project_id }
   │
   ▼
[Wait: Webhook — Plane comment /approve on this issue]
   │
   ▼
[HTTP Request: Plane API — move issue to Planning]
   │
   ▼
[Execute Workflow: agent-tl]
   │  input: { issue_id, spec_comment_id, project_id }
   │
   ▼
[HTTP Request: Plane API — get sub-issues list]
   │  GET /api/v1/workspaces/{slug}/projects/{id}/issues/?parent={issue-id}
   │
   ▼
[SplitInBatches: sub-issues]
   │  для каждого sub-issue:
   │
   ▼
[Execute Workflow: git-workspace-manager]
   │  input: { sub_issue_id, project_id, git_url }
   │
   ▼
[Execute Workflow: agent-dev]
   │  input: { sub_issue_id, worktree_path, branch, spec, architecture }
   │
   ▼
[HTTP Request: Plane API — move sub-issue to Review]
   │
   ▼
[Execute Workflow: agent-cr]  [Execute Workflow: agent-qa]
   │  (параллельно)               │  (параллельно)
   ▼                              ▼
[Merge: wait for both]
   │
   ├── CR=FAIL or QA=FAIL → loop back to agent-dev (max 3 cycles)
   │   if max_cycles → escalation
   │
   └── CR=PASS and QA=PASS:
       ▼
[HTTP Request: Git API — merge PR]
   │
   ▼
[HTTP Request: Plane API — move sub-issue to Done]
   │
   ▼
[Wait: all sub-issues done]
   │  Poll: GET sub-issues, check all in Done
   │
   ▼
[HTTP Request: Plane API — move parent issue to Done]
   │
   ▼
[Telegram: Send Message — "Task {issue-id} completed"]
```

## 2. agent-pm

Триггер: Execute Workflow trigger
Input: `{ issue_id, title, description, project_id }`

Nodes:
```
[HTTP: OpenCode — POST /session]
   │  body: { title: "ISSUE-{id}: {title}" } → session_id
   │
   ▼
[HTTP: OpenCode — POST /session/{id}/message] (agent: pm)
   │  POST /api/execute
   │  timeout: 20 min
   │  body: { system_prompt, task, tools, workspace: project_repo }
   │
   ▼
[IF: result.status == "needs_clarification"]
   │  → HTTP Request: Plane API — add comment with question
   │  → HTTP Request: Plane API — add label "blocked:needs_input"
   │  → Telegram: notify user
   │  → Wait: webhook for comment reply
   │  → retry agent-pm with user's answer
   │
   ▼
[HTTP Request: Plane API — add comment with spec.md]
   │
   ▼
[HTTP Request: Plane API — move issue to Spec Review]
   │
   ▼
[Telegram: Send Message — "Spec ready for review: {issue_id}"]
```

## 3. agent-tl

Триггер: Execute Workflow trigger
Input: `{ issue_id, spec_comment_id, project_id }`

Nodes:
```
[HTTP Request: Plane API — get comment body (spec.md)]
   │
   ▼
[Set: agent context]
   │  system_prompt = read /workspace/config/prompts/tl.system.md
   │  task = spec.md content
   │  tools = [Read, Glob, Grep, Write, Bash(readonly)]
   │
   ▼
[HTTP Request: OpenCode Server]
   │  timeout: 25 min
   │
   ▼
[HTTP Request: Plane API — add comment with architecture.md]
   │
   ▼
[Loop: create sub-issues]
   │  For each decomposition item:
   │  ├── POST /api/v1/workspaces/{slug}/projects/{id}/issues/
   │  │   body: { name: "SUB-00N: {title}", description: "...",
   │  │           parent: {issue_id}, state: "Backlog" }
   │  │
   │  ├── POST /api/v1/.../issues/{sub-issue-id}/links/
   │  │   body: { metadata: {}, title: "blocks", url: "{parent-issue-url}" }
   │  │   → sub-issue blocks parent
   │  │
   │  └── POST /api/v1/.../issues/{parent-id}/links/
   │      body: { metadata: {}, title: "blocked by", url: "{sub-issue-url}" }
   │      → parent blocked by sub-issue
   │
   ▼
[HTTP Request: Plane API — move parent issue to Development]
   │
   ▼
[Telegram: Send Message — "Architecture ready. {N} sub-tasks created."]
```

## 4. agent-dev

Триггер: Execute Workflow trigger
Input: `{ sub_issue_id, worktree_path, branch, spec_url, architecture_url, project_id }`

Nodes:
```
[Set: agent context]
   │  system_prompt = read /workspace/config/prompts/dev.system.md
   │  task = sub_issue description
   │  tools = [Read, Write, Edit, Bash, Glob, Grep]
   │  workspace = worktree_path
   │  env:
   │    worktree_path: {worktree_path}
   │    branch_name: {branch}
   │
   ▼
[HTTP Request: OpenCode Server]
   │  timeout: 45 min
   │
   ▼
[IF: result.error]
   │  → IF retry_count < 2 → wait 2min → retry
   │  → ELSE → error handler
   │
   ▼
[HTTP Request: Git API — create PR]
   │  POST /repos/{owner}/{repo}/pulls
   │  body: { head: {branch}, base: "main", title: "...", body: "..." }
   │
   ▼
[HTTP Request: Plane API — comment on sub-issue]
   │  "PR created: {pr_url}\nSummary: ..."
   │
   ▼
[Return: { pr_url, sub_issue_id, worktree_path }]
```

## 5. agent-cr

Триггер: Execute Workflow trigger
Input: `{ pr_url, spec_url, architecture_url, sub_issue_id }`

Nodes:
```
[HTTP Request: Git API — get PR diff]
   │
   ▼
[Set: agent context]
   │  system_prompt = read /workspace/config/prompts/cr.system.md
   │  task = spec + architecture + PR diff
   │  tools = [Read, Glob, Grep, Bash(readonly)]
   │
   ▼
[HTTP Request: OpenCode Server]
   │  timeout: 20 min
   │
   ▼
[SWITCH: result.status]
   ├── PASS:
   │   → HTTP Request: Git API — approve PR
   │   → RETURN: { status: "pass" }
   ├── PASS+NOTE:
   │   → HTTP Request: Git API — approve PR + comment notes
   │   → RETURN: { status: "pass" }
   └── FAIL:
       → HTTP Request: Git API — request changes + comment
       → RETURN: { status: "fail", comments: [...] }
```

## 6. agent-qa

Триггер: Execute Workflow trigger
Input: `{ branch, spec_url, sub_issue_id, worktree_path }`

Nodes:
```
[Set: agent context]
   │  system_prompt = read /workspace/config/prompts/qa.system.md
   │  task = "Test branch {branch} against spec at {spec_url}"
   │  tools = [Read, Glob, Grep, Bash]
   │  workspace = worktree_path
   │
   ▼
[HTTP Request: OpenCode Server]
   │  timeout: 30 min
   │
   ▼
[SWITCH: result.status]
   ├── PASS:
   │   → HTTP Request: Plane API — comment test report
   │   → RETURN: { status: "pass" }
   ├── FAIL:
   │   → HTTP Request: Plane API — comment test report
   │   → RETURN: { status: "fail" }
   └── BUG:
       → HTTP Request: Plane API — create bug ticket
       → HTTP Request: Plane API — link bug "related to" sub-issue
       → RETURN: { status: "bug", bug_issue_id }
```

## 7. git-workspace-manager

Триггер: Execute Workflow trigger
Input: `{ project_id, sub_issue_id, git_url }`

Nodes:
```
[Set: worktree path]
   │  path = /workspace/.worktrees/{project_id}-ISSUE-{sub_issue_id}/
   │
   ▼
[Execute Command: git clone --bare {git_url} {path}/.bare]
   │  IF directory already exists → skip clone
   │
   ▼
[Execute Command: git --git-dir={path}/.bare worktree add {path}/main main]
   │
   ▼
[Execute Command: cd {path}/main && git checkout -b issue-{sub_issue_id}-{slug}]
   │
   ▼
[Return: { worktree_path, branch }]
```

Бонус: Cleanup workflow (вызывается после merge или cancel):
```
[Execute Command: rm -rf {worktree_path}]
[Execute Command: git --git-dir={bare_path} worktree prune]
```

## 8. telegram-bot

Триггер: Webhook (Telegram: message)
Input: `{ message.text, message.chat.id }`

Nodes:
```
[SWITCH: parse command from message.text]
   │
   ├── /task {description}:
   │   → HTTP Request: Plane API — create issue
   │     body: { name: title_from_description, description, state: "Backlog" }
   │   → Telegram: reply "Task created: {issue_id}"
   │
   ├── /approve {issue-id}:
   │   → HTTP Request: Plane API — add comment "/approve"
   │   → Telegram: reply "Approved. Moving to Planning."
   │
   ├── /retry {issue-id}:
   │   → HTTP Request: Plane API — add comment "/retry"
   │   → Resume dev-pipeline webhook for that issue
   │   → Telegram: reply "Retrying {issue-id}"
   │
   ├── /skip {issue-id}:
   │   → HTTP Request: Plane API — add comment "/skip"
   │   → Telegram: reply "Skipping current stage for {issue-id}"
   │
   ├── /status {issue-id}:
   │   → HTTP Request: Plane API — get issue
   │   → Telegram: reply "Issue {id}: {state} | Labels: {labels}"
   │
   ├── /cancel {issue-id}:
   │   → HTTP Request: Plane API — move to Cancelled
   │   → Telegram: reply "Cancelled {issue-id}"
   │
   └── /assign {issue-id}:
       → HTTP Request: Plane API — assign to user
       → Telegram: reply "Assigned {issue-id} to you"
```

## 9. healthcheck (cron)

Триггер: Cron (every 1 hour)

Nodes:
```
[HTTP Request: OpenCode /api/health]
[HTTP Request: Plane API /api/v1/auth/me/]
[HTTP Request: Git API /user]
   │
   ▼
[IF: any failed]
   │  → Telegram: Send Message "Healthcheck FAILED: {service} is down"
   │  → Log to file
   ▼
[NoOp: all OK]
```
```

- [ ] **Step 2: Commit**

```bash
git -C /workspace/plane add /workspace/config/n8n-workflows.md
git -C /workspace/plane commit --no-verify -m "docs: add n8n workflow structures for all 8 workflows"
```

---

### Task 16: Настройка n8n credentials и импорт

**Ручные действия в n8n UI.**

**Files:**
- Create: `/workspace/config/N8N_SETUP.md`

- [ ] **Step 1: Создать N8N_SETUP.md с инструкцией**

```markdown
# n8n Setup Guide

## 1. Credentials (Settings → Credentials)

### Plane API
- Type: HTTP Request Auth (Header Auth or OAuth2)
- Name: "Plane API"
- Header: Authorization: Bearer <plane-api-token>
- Base URL: https://<plane-host>/api/v1

### Git Provider
- Type: GitHub / GitLab / Gitea node credential
- Token: <personal-access-token> (repo scope)
- Or: SSH Key (if using SSH)

### OpenCode Server
- Type: HTTP Request Auth
- Name: "OpenCode Server"
- Base URL: http://<opencode-host>:<port>

### Telegram Bot
- Type: Telegram API
- Access Token: <bot-token>

## 2. Environment Variables (Settings → Environment)

```
WORKSPACE_ROOT=/workspace/.worktrees
CONFIG_PATH=/workspace/config
MAX_PARALLEL_SUBTASKS=5
DEFAULT_TIMEOUT_MIN=30
TELEGRAM_CHAT_ID=<chat-id>
```

## 3. Import Workflows

For each workflow from n8n-workflows.md:
1. Create New Workflow
2. Build nodes according to the structure
3. Assign credentials to HTTP Request nodes
4. Activate webhook triggers
5. Enable workflow (toggle Active)

## 4. Verification

After all workflows are active:
- dev-pipeline: Webhook URL should be accessible
- telegram-bot: Webhook should be set via setWebhook
- healthcheck: Should show "active" with next run time
```

- [ ] **Step 2: Commit**

```bash
git -C /workspace/plane add /workspace/config/N8N_SETUP.md
git -C /workspace/plane commit --no-verify -m "docs: add n8n setup guide"
```

---

### Task 17: End-to-end валидация

**Files:** нет (ручная проверка)

- [ ] **Step 1: Настроить webhook Plane → n8n**

В Plane: Settings → Webhooks → New Webhook
- URL: `https://<n8n-host>/webhook/dev-pipeline`
- Events: `issue.created`, `issue.updated`, `issue.comment.created`
- Secret: сгенерировать, сохранить в `plane.yaml`

- [ ] **Step 2: Создать тестовый тикет**

В Plane UI:
```
Title: [Feature] Добавить Healthcheck endpoint
Description: Нужен HTTP GET /health, который возвращает {"status": "ok", "timestamp": "..."}
```

- [ ] **Step 3: Проверить цепочку этапов**

Ожидаемое поведение:
1. Тикет создан → через 5-10 сек перемещается в Spec Writing
2. PM агент оставляет комментарий с вопросами (или сразу spec)
3. Если вопросы → ждём блокировки. Отвечаем → PM продолжает
4. PM публикует spec.md → тикет в Spec Review
5. Telegram нотификация "Spec ready for review"
6. Пишем `/approve` в комментарий → тикет в Planning
7. TL агент публикует architecture.md + создаёт sub-issues
8. Sub-issues должны быть связаны с родителем (blocked by)
9. Родитель в Development, sub-issues запускаются
10. Dev создаёт PR → sub-issue в Review
11. CR и QA работают → sub-issue в Done
12. Все sub-issues Done → родитель в Done
13. Telegram: "Task completed"

- [ ] **Step 4: Проверить обработку ошибок**

- Создать тикет с неясным описанием → PM задаёт вопросы
- Симулировать timeout (выключить OpenCode) → retry + эскалация
- Написать `/retry` → перезапуск этапа

- [ ] **Step 5: Проверить Telegram бота**

```
/task Добавить кнопку Logout → проверяем что тикет создан в Plane
/status <issue-id> → проверяем что возвращает статус
/approve <issue-id> → проверяем что пайплайн продолжается
```

- [ ] **Step 6: Задокументировать результаты валидации**

```bash
echo "# E2E Validation Results

Date: $(date -I)
Status: (pass / partial / fail)

## Issue: [Feature] Healthcheck endpoint
- PM spec: ...
- TL architecture: ...
- Dev PR: ...
- CR review: ...
- QA test: ...
- Final: ...

## Issues found
- ...

## Next steps
- ...
" > /workspace/config/VALIDATION_RESULTS.md
```

- [ ] **Step 7: Commit**

```bash
git -C /workspace/plane add /workspace/config/VALIDATION_RESULTS.md
git -C /workspace/plane commit --no-verify -m "docs: add E2E validation results"
```

---

### Финальный результат

После выполнения всех 17 задач структура проекта:

```
/workspace/config/
├── plane.yaml                   # Task 2
├── n8n.yaml                     # Task 3
├── opencode.yaml                # Task 4
├── git.yaml                     # Task 5
├── telegram.yaml                # Task 6
├── projects.yaml                # Task 7
├── PLANE_SETUP.md               # Task 14
├── n8n-workflows.md             # Task 15
├── N8N_SETUP.md                 # Task 16
└── VALIDATION.md                # Task 17

.opencode/agents/
├── pm.md                        # Task 8
├── tl.md                        # Task 8
├── dev.md                       # Task 8
├── cr.md                        # Task 8
└── qa.md                        # Task 8

Настроено вручную:
├── Plane: статусы, labels, webhooks, relations
├── n8n: credentials, 8 workflows, environment variables
├── Telegram: бот, команды, webhook
└── Git: SSH ключ, git config
```
