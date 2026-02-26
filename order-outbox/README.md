# Order Outbox Example (Task 2)

Мінімальний приклад завершення замовлення з доменними подіями та transactional outbox.

- **domain/** — агрегат `Order`, події (`OrderCompletedEvent`), `EventRaiser` для збору подій.
- **contracts/** — інтерфейс репозиторія (`Retrieve`, `UpdateMut`, `OutboxMuts(order, createdAt)`).
- **usecases/complete_order/** — інтерактор: завантажити → `Complete(now)` → зібрати plan (order + outbox) → `Apply(plan)`.
- **repo/** — заглушки репозиторія та outbox; у `OutboxMuts` використовується **createdAt** з use case, а не `time.Now()` у репо (див. ANSWERS.md Q5).

Кореневі файли завдання 2: **REVIEW.md**, **ANSWERS.md**, **SCHEMA.sql** у корені репозиторію.
