# E2E Validation Plan

Date: (fill after validation)
Status: (pass / partial / fail)

## Проверка 1: Webhook Plane -> n8n

- Webhook создан в Plane: Settings -> Webhooks
- URL указывает на n8n webhook dev-pipeline
- События: issue.created, issue.updated, issue.comment.created

## Проверка 2: Тестовый тикет

Создать тикет в Plane:
```
Title: [Feature] Добавить Healthcheck endpoint
Description: Нужен HTTP GET /health, возвращающий {"status": "ok", "timestamp": "..."}
```

### Ожидаемая цепочка:

1. Тикет создан -> через 5-10 сек перемещается в Spec Writing
2. PM агент оставляет комментарий с вопросами ИЛИ сразу spec
3. Если вопросы -> ждём блокировки. Отвечаем -> PM продолжает
4. PM публикует spec.md -> тикет в Spec Review
5. Telegram нотификация "Spec ready for review"
6. Пишем /approve в комментарий -> тикет в Planning
7. TL агент публикует architecture.md + создаёт sub-issues
8. Sub-issues связаны с родителем (blocked by)
9. Родитель в Development, sub-issues запускаются
10. Dev создаёт PR -> sub-issue в Review
11. CR и QA работают параллельно -> sub-issue в Done
12. Все sub-issues Done -> родитель в Done
13. Telegram: "Task completed"

## Проверка 3: Обработка ошибок

- [ ] Тикет с неясным описанием -> PM задаёт вопросы
- [ ] Симуляция timeout -> retry + эскалация
- [ ] Команда /retry -> перезапуск этапа

## Проверка 4: Telegram бот

- [ ] /task "Добавить кнопку Logout" -> тикет создан в Plane
- [ ] /status <issue-id> -> возвращает статус
- [ ] /approve <issue-id> -> пайплайн продолжается

## Результаты

### Пройдено:
- ...

### Найдены проблемы:
- ...

### Следующие шаги:
- ...
