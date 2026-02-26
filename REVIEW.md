# Code Review: Buggy Order Completion (Direct Publish)

## 1. Why direct publish breaks reliability

Publishing the event **after** the database update, and outside the same transaction, breaks **atomicity** and **reliability**:

- The order is persisted in one operation.
- The event is published in a **separate** operation (e.g. to a message bus).
- If the second step fails (network, broker down, timeout), the order is already updated but the event is never delivered. Consumers never see `OrderCompletedEvent`, so downstream systems (inventory, notifications, billing) stay inconsistent with the source of truth.
- There is no single atomic “order updated + event published” guarantee, so the system can end up in a state where the write succeeded and the publish failed, with no built-in way to retry or recover the event.

So: **direct publish is not reliable** because success of the business operation and success of the notification are independent; a failure of the latter cannot be retried within the same transaction.

## 2. Exact failure scenario

1. Customer completes the order.
2. `uc.db.Update(order)` runs and **commits** — order status is now `Completed` in the DB.
3. Before or during `uc.eventBus.Publish(event)`, something fails:
   - network partition to the message broker,
   - broker returns an error or times out,
   - process crashes,
   - or the process is killed.
4. Result: the order is **completed** in the database, but **no event** is ever published (or it’s unclear if it was). Consumers never get `OrderCompletedEvent`. The code returns an error to the caller, but the order is already updated — so we have **inconsistent state** and no automatic way to publish the event later, because it was never stored.

So the “exact” failure is: **DB update succeeds, then publish fails (or is skipped), and the event is lost.**

## 3. Why outbox must be in the same transaction

The outbox must be written **in the same transaction** as the aggregate (order) update so that:

- **Atomicity**: Either both “order row updated” and “outbox row inserted” commit, or neither does. There is no state where the order is completed but the outbox has no corresponding event.
- **Recovery**: A background worker can later read from the outbox and publish. If the transaction committed, the event is always there; if it didn’t, neither the order nor the outbox row exists.
- **At-least-once delivery**: The worker can retry publishing until success and then mark the outbox row as processed. No event is lost due to a failed publish after the fact.

So: **same transaction** gives one atomic unit of work (order + outbox row) and a reliable, retriable source of events for the worker.

---

## Українською (UA)

# Розбір коду: помилкова реалізація завершення замовлення (пряма публікація)

### 1. Чому пряма публікація ламає надійність

Публікація події **після** оновлення БД і поза тією самою транзакцією порушує **атомарність** та **надійність**:

- Замовлення зберігається в одній операції.
- Подія публікується в **окремій** операції (наприклад, у чергу повідомлень).
- Якщо друга операція впаде (мережа, брокер недоступний, таймаут), замовлення вже оновлене, а подія не буде доставлена. Споживачі не побачать `OrderCompletedEvent`, тож підсистеми (склад, сповіщення, білінг) залишаться неузгодженими з джерелом правди.
- Немає єдиної атомарної гарантії «замовлення оновлено й подія опублікована», тому система може опинитися в стані, коли запис пройшов успішно, а публікація — ні, без вбудованого способу повторити або відновити подію.

Тобто **пряма публікація ненадійна**: успіх бізнес-операції та успіх сповіщення незалежні; при падінні другого його неможливо повторити в межах тієї самої транзакції.

### 2. Конкретний сценарій збою

1. Клієнт завершує замовлення.
2. Виконується `uc.db.Update(order)` і **коміт** — статус замовлення в БД тепер `Completed`.
3. До або під час `uc.eventBus.Publish(event)` щось йде не так: мережева помилка до брокера, помилка/таймаут брокера, падіння процесу або його примусове завершення.
4. Підсумок: замовлення **завершене** в БД, але **подія так і не опублікована** (або незрозуміло, чи була). Споживачі не отримують `OrderCompletedEvent`. Код повертає помилку викликачу, але замовлення вже оновлене — виходить **неузгоджений стан** і немає автоматичного способу опублікувати подію пізніше, бо вона ніде не збережена.

Точний збій: **оновлення БД проходить успішно, потім публікація не вдається (або пропускається), і подія губиться.**

### 3. Чому outbox має бути в тій самій транзакції

Запис у outbox має відбуватися **в тій самій транзакції**, що й оновлення агрегату (замовлення), щоб:

- **Атомарність**: або одночасно зафіксовані й оновлення рядка замовлення, і вставка рядка outbox, або жодне з них. Немає стану «замовлення завершене, а в outbox немає відповідної події».
- **Відновлення**: фоновый воркер зможе пізніше читати з outbox і публікувати. Якщо транзакція закомітилась — подія завжди там; якщо ні — немає ні оновленого замовлення, ні рядка outbox.
- **Доставка мінімум один раз**: воркер може повторювати публікацію до успіху і лише потім позначити рядок outbox як оброблений. Подія не губиться через невдалу публікацію після факту.

Тобто **та сама транзакція** дає один атомарний одиницю роботи (замовлення + рядок outbox) і надійне, повторюване джерело подій для воркера.
