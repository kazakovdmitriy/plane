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
[Set: agent context]
   |  system_prompt = read /workspace/config/prompts/pm.system.md
   |  task = "Analyze issue: {title}\n{description}"
   |  tools = [Read, Glob, Grep, WebFetch, Write]
   v
[HTTP: OpenCode Server]
   |  POST /api/execute
   |  timeout: 20 min
   |  body: { system_prompt, task, tools, workspace: project_repo }
   v
[IF: result.status == "needs_clarification"]
   |  -> HTTP: Plane API — add comment with question
   |  -> HTTP: Plane API — add label "blocked:needs_input"
   |  -> Telegram: notify user
   |  -> Wait: webhook for comment reply
   |  -> retry agent-pm with user's answer
   v
[HTTP: Plane API — add comment with spec.md]
   v
[HTTP: Plane API — move issue to Spec Review]
   v
[Telegram: "Spec ready for review: {issue_id}"]
```

## 3. agent-tl

**Триггер:** Execute Workflow trigger
**Input:** { issue_id, spec_comment_id, project_id }

```
[HTTP: Plane API — get comment body (spec.md)]
   v
[Set: agent context]
   |  system_prompt = read /workspace/config/prompts/tl.system.md
   |  task = spec.md content
   |  tools = [Read, Glob, Grep, Write, Bash(readonly)]
   v
[HTTP: OpenCode Server]
   |  timeout: 25 min
   v
[HTTP: Plane API — add comment with architecture.md]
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
[Set: agent context]
   |  system_prompt = read /workspace/config/prompts/dev.system.md
   |  task = sub_issue description
   |  tools = [Read, Write, Edit, Bash, Glob, Grep]
   |  workspace = worktree_path
   |  env: worktree_path, branch_name
   v
[HTTP: OpenCode Server]
   |  timeout: 45 min
   v
[IF: result.error]
   |  -> IF retry_count < 2 -> wait 2min -> retry
   |  -> ELSE -> error handler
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
[Set: agent context]
   |  system_prompt = read /workspace/config/prompts/qa.system.md
   |  task = "Test branch {branch} against spec at {spec_url}"
   |  tools = [Read, Glob, Grep, Bash]
   |  workspace = worktree_path
   v
[HTTP: OpenCode Server]
   |  timeout: 30 min
   v
[SWITCH: result.status]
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
[HTTP: OpenCode /api/health]
[HTTP: Plane API /api/v1/auth/me/]
[HTTP: Git API /user]
   v
[IF: any failed]
   |  -> Telegram: "Healthcheck FAILED: {service} is down"
   |  -> Log to file
   v
[NoOp: all OK]
```
