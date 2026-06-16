# GitHub MCP demo

Этот MCP-сервер нужен для финальной части demo workflow:

```text
агент исправил баг -> создал commit -> запушил ветку -> создал Pull Request в master
```

В GitHub это называется Pull Request. На GitLab аналогичный объект обычно называют Merge Request.

## Что умеет MCP-сервер

`cmd/github-mcp/main.go` предоставляет tools:

- `github_create_repo` — создает репозиторий `edu-platform-demo` в GitHub и настраивает локальный `origin`;
- `github_commit_all` — делает `git add .` и commit;
- `github_push_branch` — пушит локальную ветку в GitHub;
- `github_create_pull_request` — создает Pull Request из ветки в `master`.

## Что нужно подготовить

Нужен GitHub token с правами:

- `repo` для private repository;
- `public_repo` достаточно, если репозиторий будет public.

Token не нужно писать в git remote. MCP-сервер читает его из env `GITHUB_TOKEN`.

## Как собрать

На рабочем компьютере demo предполагается запускать из:

```text
/Users/s.salnikov/Documents/Developers/edu-platform-demo
```

После clone:

```bash
cd /Users/s.salnikov/Documents/Developers/edu-platform-demo
go build -o bin/github-mcp ./cmd/github-mcp
```

## Пример MCP config

```json
{
  "mcpServers": {
    "githubDemo": {
      "type": "stdio",
      "command": "/Users/s.salnikov/Documents/Developers/edu-platform-demo/bin/github-mcp",
      "env": {
        "GITHUB_OWNER": "meandmypupsic",
        "GITHUB_TOKEN": "PASTE_TOKEN_HERE",
        "GITHUB_DEMO_WORKSPACE": "/Users/s.salnikov/Documents/Developers/edu-platform-demo"
      },
      "autoApprove": [
        "github_create_repo",
        "github_commit_all",
        "github_push_branch",
        "github_create_pull_request"
      ],
      "initialState": "enabled",
      "timeout": 60
    }
  }
}
```

## Prompt для агента

```text
Создай GitHub workflow для demo-проекта.

Используй GitHub MCP tools, а не shell-команды:
- github_create_repo
- github_commit_all
- github_push_branch
- github_create_pull_request

Сделай:
1. Создай репозиторий `edu-platform-demo` в GitHub.
2. Убедись, что базовая ветка называется `master`.
3. Запушь текущее состояние проекта в `master`.
4. После исправления бага создай ветку `fix/lesson-recipients`.
5. Закоммить изменения.
6. Запушь ветку.
7. Создай Pull Request из `fix/lesson-recipients` в `master`.

Сначала покажи план действий. Не выполняй GitHub operations, пока я не подтвержу.
```
