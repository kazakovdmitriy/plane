# Plane Setup Checklist

## Статусы (Project Settings -> States)

Группа Unstarted:
- Spec Writing      (создать)
- Spec Review       (создать)
- Planning          (создать)
  Todo можно удалить

Группа Started:
- Development       (создать)
- Review            (создать)
  In Progress можно удалить

Группа Backlog: Backlog (оставить)
Группа Completed: Done (оставить)
Группа Cancelled: Cancelled (оставить)

## Labels (Project Settings -> Labels)

- blocked:needs_input   (цвет: оранжевый)
- blocked:external      (цвет: красный)
- priority:critical     (цвет: фиолетовый)

## Связи задач (Project Settings -> Features)

- Relations: ON
- Типы связей: blocked by, blocks, related to — должны быть активны

## Webhooks (Project Settings -> Webhooks)

- URL: https://<n8n-host>/webhook/dev-pipeline
- Events: issue.created, issue.updated, issue.comment.created
- Secret: сгенерировать, сохранить в config/plane.yaml
- Headers: Authorization: Bearer <plane-api-token>
