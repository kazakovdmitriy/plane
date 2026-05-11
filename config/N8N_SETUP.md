# n8n Setup Guide

## 1. Credentials (Settings -> Credentials)

### Plane API
- Type: HTTP Request Auth (Header Auth)
- Name: "Plane API"
- Header: Authorization: Bearer <plane-api-token>
- Base URL: https://<plane-host>/api/v1

### Git Provider
- Type: GitHub / GitLab / Gitea node credential
- Token: <personal-access-token> (repo scope)
- Or: SSH Key (if using SSH auth)

### OpenCode Server
- Type: HTTP Request Auth
- Name: "OpenCode Server"
- Base URL: http://<opencode-host>:<port>

### Telegram Bot
- Type: Telegram API
- Access Token: <bot-token>

## 2. Environment Variables (Settings -> Environment)

```
WORKSPACE_ROOT=/workspace/.worktrees
CONFIG_PATH=/workspace/config
MAX_PARALLEL_SUBTASKS=5
DEFAULT_TIMEOUT_MIN=30
TELEGRAM_CHAT_ID=<chat-id>
```

## 3. Import Workflows

For each workflow from `config/n8n-workflows.md`:
1. Create New Workflow in n8n
2. Build nodes according to the structure
3. Assign credentials to HTTP Request nodes
4. Activate webhook triggers
5. Enable workflow (toggle Active)

## 4. Verification

After all workflows are active:
- dev-pipeline: Webhook URL should be accessible
- telegram-bot: Webhook should be set via setWebhook API
- healthcheck: Should show "active" with next run time
