# n8n Workflows Structure

Ниже структура всех 8+1 workflow для построения в n8n UI.

## 1. dev-pipeline (главный оркестратор)

**Триггер:** Webhook (Plane: issue.created)

**Nodes:**

```
[Webhook: Plane New Issue]
   |  переменные: issue.id, issue.title, issue.project_id
   v
[HTTP: Plane API — move issue to Spec Writing]
   |  PATCH /api/v1/workspaces/{slug}/projects/{id}/issues/{issue-id}/
   |  body: { "state": "Spec Writing" }
   v
[Execute Workflow: agent-pm]
   |  input: { issue_id, title, description, project_id }
   v
[Wait: Webhook — Plane comment /approve on this issue]
   v
[HTTP: Plane API — move issue to Planning]
   v
[Execute Workflow: agent-tl]
   |  input: { issue_id, spec_comment_id, project_id }
   v
[HTTP: Plane API — get sub-issues list]
   |  GET /api/v1/workspaces/{slug}/projects/{id}/issues/?parent={issue-id}
   v
[SplitInBatches: sub-issues]
   |  для каждого sub-issue:
   v
[Execute Workflow: git-workspace-manager]
   |  input: { sub_issue_id, project_id, git_url }
   v
[Execute Workflow: agent-dev]
   |  input: { sub_issue_id, worktree_path, branch, spec, architecture }
   v
[HTTP: Plane API — move sub-issue to Review]
   v
[Execute Workflow: agent-cr]  +  [Execute Workflow: agent-qa]
   |  (параллельно)                  |  (параллельно)
   v                                 v
[Merge: wait for both]
   |
   +-- CR=FAIL or QA=FAIL -> loop back to agent-dev (max 3 cycles)
   |   if max_cycles -> escalation
   |
   +-- CR=PASS and QA=PASS:
       v
   [HTTP: Git API — merge PR]
       v
   [HTTP: Plane API — move sub-issue to Done]
       v
[Wait: all sub-issues done]
   |  Poll: GET sub-issues, check all in Done
   v
[HTTP: Plane API — move parent issue to Done]
   v
[Telegram: Send Message — "Task {issue-id} completed"]
```

## 2. agent-pm

**Триггер:** Execute Workflow trigger
**Input:** { issue_id, title, description, project_id }

```
[HTTP: OpenCode — create session]
   |  POST /session
   |  body: { title: "ISSUE-{issue_id}: {title}" }
   |  → session_id

[HTTP: OpenCode — send message with agent]
   |  POST /session/{session_id}/message
   |  timeout: 20 min
   |  body: {
   |    agent: "pm",
   |    model: "deepseek-v4-pro",
   |    system: "Проект: {project_name}, репо: {git_url}",
   |    parts: [{ type: "text", text: "Проанализируй тикет:\n# {title}\n{description}" }]
   |  }
   |  → response.parts[0].text — результат агента
   v
[IF: результат содержит "уточняющие вопросы" или "вопросы"]
   |  → HTTP: Plane API — add comment with question
   |  → HTTP: Plane API — add label "blocked:needs_input"
   |  → Telegram: notify user
   |  → Wait: webhook for comment reply
   |  → HTTP: OpenCode — POST /session/{session_id}/message (продолжение с ответом)
   v
[HTTP: Plane API — add comment with spec.md]
   |  body: { comment: response.parts[0].text }
   v
[HTTP: Plane API — move issue to Spec Review]
   v
[HTTP: OpenCode — delete session]
   |  DELETE /session/{session_id}
   v
[Telegram: "Spec ready for review: {issue_id}"]
```

## 3. agent-tl

**Триггер:** Execute Workflow trigger
**Input:** { issue_id, spec_comment_id, project_id }

```
[HTTP: Plane API — get comment body (spec.md)]
   v
[HTTP: OpenCode — create session]
   |  POST /session
   |  body: { title: "ISSUE-{issue_id}: Architecture" }
   |  → session_id

[HTTP: OpenCode — send message with agent]
   |  POST /session/{session_id}/message
   |  timeout: 25 min
   |  body: {
   |    agent: "tl",
   |    model: "deepseek-v4-pro",
   |    parts: [{ type: "text", text: "Спроектируй архитектуру:\n{spec.md}" }]
   |  }
   v
[HTTP: Plane API — add comment with architecture.md]
   v
[HTTP: OpenCode — delete session]
   |  DELETE /session/{session_id}
   v
[Loop: create sub-issues]
   |  For each decomposition item:
   |  +-- POST /api/v1/.../issues/ { name: "SUB-00N: {title}", description, parent, state: "Backlog" }
   |  +-- POST /api/v1/.../issues/{sub-id}/links/ { title: "blocks", url: "{parent-url}" }
   |  +-- POST /api/v1/.../issues/{parent-id}/links/ { title: "blocked by", url: "{sub-url}" }
   v
[HTTP: Plane API — move parent issue to Development]
   v
[Telegram: "Architecture ready. {N} sub-tasks created."]
```

## 4. agent-dev

**Триггер:** Execute Workflow trigger
**Input:** { sub_issue_id, worktree_path, branch, spec_url, architecture_url }

```
[HTTP: OpenCode — create session]
   |  POST /session
   |  body: { title: "SUB-{sub_issue_id}: Development" }
   |  → session_id

[HTTP: OpenCode — send async (длительная задача)]
   |  POST /session/{session_id}/prompt_async
   |  body: {
   |    agent: "dev",
   |    model: "deepseek-v4-pro",
   |    system: "worktree: {worktree_path}\nbranch: {branch}\nspec: {spec_url}\narch: {architecture_url}",
   |    parts: [{ type: "text", text: "Реализуй sub-issue:\n{sub_issue_description}" }]
   |  }
   |  → 204 No Content
   v
[Wait: poll или SSE /global/event]
   |  Poll: GET /session/{session_id}/message (каждые 30 сек)
   |  timeout общий: 45 min
   |  ждём пока не появится ответ от агента
   v
[HTTP: Git API — create PR]
   |  POST /repos/{owner}/{repo}/pulls
   |  body: { head: {branch}, base: "main", title, body }
   v
[HTTP: Plane API — comment on sub-issue]
   |  "PR created: {pr_url}\nSummary: ..."
   v
[Return: { pr_url, sub_issue_id, worktree_path }]
```

## 5. agent-cr

**Триггер:** Execute Workflow trigger
**Input:** { pr_url, spec_url, architecture_url, sub_issue_id }

```
[HTTP: Git API — get PR diff]
   v
[HTTP: OpenCode — create session]
   |  POST /session
   |  body: { title: "SUB-{sub_issue_id}: Code Review" }
   |  → session_id

[HTTP: OpenCode — send message with agent]
   |  POST /session/{session_id}/message
   |  timeout: 20 min
   |  body: {
   |    agent: "cr",
   |    model: "deepseek-v4-pro",
   |    parts: [{
   |      type: "text",
   |      text: "Проведи code review PR:\n\nSpec: {spec_url}\nArchitecture: {architecture_url}\n\nPR Diff:\n{pr_diff}"
   |    }]
   |  }
   v
[HTTP: OpenCode — delete session]
   |  DELETE /session/{session_id}
   v
[SWITCH: parse result for PASS / FAIL]
   ├── PASS:
   │   → HTTP: Git API — approve PR
   │   → RETURN: { status: "pass" }
   ├── PASS+NOTE:
   │   → HTTP: Git API — approve PR + notes comment
   │   → RETURN: { status: "pass" }
   └── FAIL:
       → HTTP: Git API — request changes + comment
       → RETURN: { status: "fail", comments: [...] }
```
[HTTP: Git API — get PR diff]
   v
[Set: agent context]
   |  system_prompt = read /workspace/config/prompts/cr.system.md
   |  task = spec + architecture + PR diff
   |  tools = [Read, Glob, Grep, Bash(readonly)]
   v
[HTTP: OpenCode Server]
   |  timeout: 20 min
   v
[SWITCH: result.status]
   +-- PASS:
   |   -> HTTP: Git API — approve PR
   |   -> RETURN: { status: "pass" }
   +-- PASS+NOTE:
   |   -> HTTP: Git API — approve PR + notes comment
   |   -> RETURN: { status: "pass" }
   +-- FAIL:
       -> HTTP: Git API — request changes + comment
       -> RETURN: { status: "fail", comments: [...] }
```

## 6. agent-qa

**Триггер:** Execute Workflow trigger
**Input:** { branch, spec_url, sub_issue_id, worktree_path }

```
[HTTP: OpenCode — create session]
   |  POST /session
   |  body: { title: "SUB-{sub_issue_id}: QA Testing" }
   |  → session_id

[HTTP: OpenCode — send message with agent]
   |  POST /session/{session_id}/message
   |  timeout: 30 min
   |  body: {
   |    agent: "qa",
   |    model: "deepseek-v4-pro",
   |    system: "worktree: {worktree_path}\nbranch: {branch}",
   |    parts: [{ type: "text", text: "Протестируй feature-ветку. Spec: {spec_url}\n{sub_issue_description}" }]
   |  }
   v
[HTTP: OpenCode — delete session]
   |  DELETE /session/{session_id}
   v
[SWITCH: parse result for PASS / FAIL / BUG]
   +-- PASS:
   |   -> HTTP: Plane API — comment test report
   |   -> RETURN: { status: "pass" }
   +-- FAIL:
   |   -> HTTP: Plane API — comment test report
   |   -> RETURN: { status: "fail" }
   +-- BUG:
       -> HTTP: Plane API — create bug ticket
       -> HTTP: Plane API — link bug "related to" sub-issue
       -> RETURN: { status: "bug", bug_issue_id }
```

## 7. git-workspace-manager

**Триггер:** Execute Workflow trigger
**Input:** { project_id, sub_issue_id, git_url }

```
[Set: worktree path]
   |  path = /workspace/.worktrees/{project_id}-ISSUE-{sub_issue_id}/
   v
[Execute Command: git clone --bare {git_url} {path}/.bare]
   |  IF directory already exists -> skip clone
   v
[Execute Command: git --git-dir={path}/.bare worktree add {path}/main main]
   v
[Execute Command: cd {path}/main && git checkout -b issue-{sub_issue_id}-{slug}]
   v
[Return: { worktree_path, branch }]
```

**Cleanup (вызывается после merge или cancel):**
```
[Execute Command: rm -rf {worktree_path}]
[Execute Command: git --git-dir={bare_path} worktree prune]
```

## 8. telegram-bot

**Триггер:** Webhook (Telegram: message)
**Input:** { message.text, message.chat.id }

```
[SWITCH: parse command from message.text]
   |
   +-- /task {description}:
   |   -> HTTP: Plane API — create issue { name, description, state: "Backlog" }
   |   -> Telegram: reply "Task created: {issue_id}"
   |
   +-- /approve {issue-id}:
   |   -> HTTP: Plane API — add comment "/approve"
   |   -> Telegram: reply "Approved. Moving to Planning."
   |
   +-- /retry {issue-id}:
   |   -> HTTP: Plane API — add comment "/retry"
   |   -> Resume dev-pipeline webhook
   |   -> Telegram: reply "Retrying {issue-id}"
   |
   +-- /skip {issue-id}:
   |   -> HTTP: Plane API — add comment "/skip"
   |   -> Telegram: reply "Skipping stage for {issue-id}"
   |
   +-- /status {issue-id}:
   |   -> HTTP: Plane API — get issue
   |   -> Telegram: reply "Issue {id}: {state} | Labels: {labels}"
   |
   +-- /cancel {issue-id}:
   |   -> HTTP: Plane API — move to Cancelled
   |   -> Telegram: reply "Cancelled {issue-id}"
   |
   +-- /assign {issue-id}:
       -> HTTP: Plane API — assign to user
       -> Telegram: reply "Assigned {issue-id} to you"
```

## 9. healthcheck (cron)

**Триггер:** Cron (every 1 hour)

```
[HTTP: OpenCode /global/health]
[HTTP: Plane API /api/v1/auth/me/]
[HTTP: Git API /user]
   v
[IF: any failed]
   |  -> Telegram: "Healthcheck FAILED: {service} is down"
   |  -> Log to file
   v
[NoOp: all OK]
```
