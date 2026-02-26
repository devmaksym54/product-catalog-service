# Answers: Domain Events and Outbox Pattern

## Q1: Why "at-least-once" and not "exactly-once"? How should consumers handle this?

**Why at-least-once:**  
The worker reads the event, publishes it (e.g. to Kafka), then marks the outbox row as processed. If it **crashes after publish but before marking**, on restart it will read the same row again (still unprocessed) and publish again. So the same event can be delivered more than once — hence **at-least-once**, not exactly-once.

**How consumers should handle:**  
Consumers must be **idempotent**: processing the same event twice should have the same effect as processing it once. For example:

- Use a **unique key** (e.g. `event_id` or `order_id + event_type + version`) and skip or overwrite if already applied.
- Store processed event IDs and deduplicate before applying side effects.
- For “set” semantics (e.g. “order completed”): overwrite state by order ID instead of incrementing; then duplicate events don’t double-apply.

So: design for **at-least-once** and **idempotent consumption**.

---

## Q2: Outbox table schema (columns, types, indexes, preventing double processing)

**Columns and types (example):**

| Column        | Type          | Purpose |
|---------------|---------------|--------|
| `event_id`    | STRING(36) PK | Unique event id (e.g. UUID). |
| `aggregate_type` | STRING(50) | e.g. "order". |
| `aggregate_id`   | STRING(36) | e.g. order ID. |
| `event_type`     | STRING(100) | e.g. "order.completed". |
| `payload`        | STRING(MAX) or JSON | Serialized event. |
| `status`         | STRING(20) | "pending" / "processed". |
| `created_at`     | TIMESTAMP   | For ordering and polling. |
| `processed_at`   | TIMESTAMP   | When worker marked it done. |
| `version` / `seq`| INT64 (optional) | For ordering per aggregate. |

**Indexes:**

- `(status, created_at)` — worker queries `WHERE status = 'pending' ORDER BY created_at` to process in order and limit batch.
- `(aggregate_id, created_at)` — optional; for debugging or per-aggregate replay.

**Preventing processing the same event twice:**

- **Idempotency in the worker:** use `event_id` as the idempotency key. Before publishing, check (e.g. in a side store or in the broker) if this `event_id` was already published; if yes, skip or no-op and still mark as processed.
- **Single-worker / locking:** only one worker (or one lease per partition) processes a given outbox row; e.g. `SELECT ... FOR UPDATE SKIP LOCKED` (or Spanner equivalent) so the same row isn’t taken by two workers.
- **Mark processed in same DB (or same consistency boundary):** when marking `status = 'processed'` and `processed_at = now()`, do it in a way that is consistent with the read (e.g. same DB transaction or same store), so after a crash we don’t “forget” that we already processed it.

So: **unique `event_id`** + **worker idempotency** + **controlled concurrency** (e.g. single consumer or row-level locking) prevent double processing from causing duplicate side effects.

---

## Q3: Ordering — OrderCompletedEvent (t=0) then OrderCancelledEvent (t=1); consumer processes Cancelled first, then Completed. What goes wrong? How to ensure ordering?

**What goes wrong:**  
The consumer might first apply “cancelled” (correct final state) and then apply “completed,” effectively **re-opening** the order. End state could be “completed” instead of “cancelled,” or lead to inconsistent downstream state (e.g. inventory restored then deducted again).

**How to ensure ordering:**

- **Ordered outbox consumption:** process outbox rows in **order of `created_at`** (and optionally per `aggregate_id`) so that for a given order, Completed (t=0) is always applied before Cancelled (t=1).
- **Per-aggregate ordering:** use a single partition/key per `aggregate_id` in the message broker so all events for one order are consumed in order.
- **Sequence or version on events:** each event carries a sequence number (or version) for that aggregate; consumers reject or reorder if they see a lower sequence after a higher one (e.g. “already applied cancelled, ignore completed”).
- **Idempotent + last-wins by key:** store state by `(aggregate_id, event_type)` and always overwrite with the latest event; then “cancelled” overwrites “completed” and the final state is correct even if delivered out of order (when semantics allow last-wins).

So: **ordered consumption** (and/or **per-aggregate partitioning**) plus **sequence/version or idempotent last-wins** ensures correct ordering or safe handling of out-of-order delivery.

---

## Q4: 10 million unprocessed events — strategy

- **Scale workers horizontally:** run many worker instances (with partitioning so each partition is single-threaded per key if ordering matters). Each instance polls a slice of the outbox (e.g. by `event_id` range or partition key).
- **Partition outbox:** e.g. by `aggregate_id` hash or time range; workers claim partitions (e.g. via lease) and process only their partition to avoid contention.
- **Batch processing:** read and publish in batches (e.g. 100–1000 rows per query), then mark batch as processed to reduce round-trips.
- **Prioritize:** if possible, process by priority (e.g. by `event_type` or `created_at`) so critical events are processed first.
- **Backpressure and rate limiting:** avoid overloading the message broker or downstream; use rate limits and backoff so the queue can drain steadily.
- **Monitor and alert:** track lag (oldest unprocessed `created_at`), throughput, and consumer lag; fix bottlenecks (e.g. consumer capacity, DB read capacity).
- **Optional: separate “catch-up” vs “steady-state” workers:** dedicated high-throughput catch-up workers that only run when lag is high, and normal workers for steady state.

So: **partitioning**, **batching**, **horizontal scaling**, and **monitoring** to drain the backlog without overloading the system.

---

## Q5: Bug with `time.Now()` in OutboxMuts

**What’s wrong:**  
Using `time.Now()` inside the repository when building the outbox row means the **time is taken at “build mutation” time** (e.g. when the use case builds the plan), not at the **domain event time** or at the **transaction commit time**. That can cause:

- **Inconsistency:** the event’s “occurred at” might not match the aggregate’s transaction time.
- **Ordering/durability:** in distributed or high-contention scenarios, the wall-clock time used for ordering (e.g. `created_at`) might not reflect the actual commit order.
- **Testing:** flaky tests if “now” is not controlled (e.g. no clock abstraction).

**What to use instead:**  
Use the **same time** that the domain used for the transition (e.g. when the order was completed). Pass that time from the use case into the repository, or read it from the aggregate/event:

- Pass `occurredAt time.Time` from the use case (which gets it from a clock) into the repo and use it for `created_at` (and optionally in the payload).
- Or take the timestamp from the **domain event** (e.g. `event.OccurredAt()`), so the outbox row’s `created_at` matches the event’s notion of when it happened.

So: **use the domain/event time (or the use case’s clock time)** for the outbox row’s `created_at`, not `time.Now()` inside the repo.

---

## Українською (UA)

### Q1: Чому «мінімум один раз», а не «рівно один раз»? Як мають поводитися споживачі?

**Чому at-least-once:**  
Воркер читає подію, публікує її (наприклад, у Kafka), потім позначає рядок outbox як оброблений. Якщо він **падає після публікації, але до позначення**, після перезапуску знову прочитає той самий рядок (ще не оброблений) і знову опублікує. Тому одна й та сама подія може бути доставлена більше одного разу — звідси **at-least-once**, а не exactly-once.

**Як мають поводитися споживачі:**  
Споживачі мають бути **ідемпотентними**: обробка тієї самої події двічі має давати той самий ефект, що й один раз. Наприклад:

- Використовувати **унікальний ключ** (наприклад, `event_id` або `order_id + event_type + version`) і пропускати або перезаписувати, якщо вже застосовано.
- Зберігати оброблені `event_id` і дедуплікувати перед застосуванням побічних ефектів.
- Для семантики «встановити» (наприклад, «замовлення завершене»): перезаписувати стан за order ID замість інкременту — тоді дублікати подій не призводять до подвійного застосування.

Отже: орієнтуватися на **at-least-once** та **ідемпотентну обробку**.

---

### Q2: Схема таблиці outbox (колонки, типи, індекси, запобігання подвійній обробці)

**Колонки та типи (приклад):** як у таблиці вище.

**Індекси:**

- `(status, created_at)` — воркер робить `WHERE status = 'pending' ORDER BY created_at` для обробки по порядку та обмеження батчу.
- `(aggregate_id, created_at)` — опційно; для діагностики або відтворення по агрегату.

**Як уникнути подвійної обробки однієї події:**

- **Ідемпотентність у воркері:** використовувати `event_id` як ключ ідемпотентності. Перед публікацією перевіряти (наприклад, у окремому сховищі або в брокері), чи цей `event_id` вже публікувався; якщо так — пропустити або no-op і все одно позначити як оброблений.
- **Один воркер / блокування:** лише один воркер (або один ліз на партицію) обробляє даний рядок outbox; наприклад, `SELECT ... FOR UPDATE SKIP LOCKED` (або аналог у Spanner), щоб той самий рядок не взяв другий воркер.
- **Позначати обробленим у тій самій БД:** при оновленні `status = 'processed'` і `processed_at = now()` робити це в межах тієї самої узгодженості (та сама БД або те саме сховище), щоб після збою не «забути», що подію вже обробили.

Отже: **унікальний `event_id`** + **ідемпотентність воркера** + **контрольована конкурентність** запобігають тому, щоб подвійна обробка призводила до дубльованих побічних ефектів.

---

### Q3: Порядок подій — OrderCompletedEvent (t=0), потім OrderCancelledEvent (t=1); споживач спочатку обробив Cancelled, потім Completed. Що не так? Як забезпечити порядок?

**Що не так:**  
Споживач може спочатку застосувати «скасовано» (правильний фінальний стан), а потім «завершено» — по суті **знову відкрити** замовлення. Кінцевий стан може стати «завершене» замість «скасоване» або призвести до неузгодженості (наприклад, склад повернуто, потім знову списано).

**Як забезпечити порядок:**

- **Упорядковане читання outbox:** обробляти рядки outbox **за порядком `created_at`** (і за потреби за `aggregate_id`), щоб для одного замовлення Completed (t=0) завжди застосовувався перед Cancelled (t=1).
- **Порядок по агрегату:** один партиційний ключ на `aggregate_id` у брокері, щоб усі події одного замовлення споживалися по порядку.
- **Номер послідовності або версія в події:** кожна подія несе порядковий номер (версію) агрегату; споживач відкидає або переупорядковує, якщо після більшого номера приходить менший.
- **Ідемпотентність + останній виграває за ключем:** зберігати стан за `(aggregate_id, event_type)` і завжди перезаписувати останньою подією; тоді «скасовано» перезапише «завершено», і фінальний стан коректний навіть при невпорядкованій доставці (коли семантика дозволяє last-wins).

---

### Q4: 10 мільйонів необроблених подій — стратегія

- **Горизонтальне масштабування воркерів:** багато інстансів воркерів (з партиціонуванням, щоб порядок зберігався там, де він потрібен). Кожен інстанс обробляє свою частину outbox (наприклад, діапазон `event_id` або партиційний ключ).
- **Партиціонування outbox:** наприклад, за хешем `aggregate_id` або часовим діапазоном; воркери забирають партиції (наприклад, через ліз) і обробляють лише свою.
- **Батчова обробка:** читати й публікувати батчами (наприклад, 100–1000 рядків за запит), потім позначити батч як оброблений.
- **Пріоритизація:** за можливості обробляти спочатку критичні події (за `event_type` або `created_at`).
- **Backpressure та обмеження швидкості:** не перевантажувати брокера та споживачів; використовувати обмеження та backoff.
- **Моніторинг та алерти:** відстежувати лаг (найстаріший необроблений `created_at`), пропускну здатність, лаг споживачів.
- **Опційно: окремі воркери «доганяння» та звичайні** для стаціонарного стану.

---

### Q5: Баг з `time.Now()` у OutboxMuts

**Що не так:**  
Використання `time.Now()` у репозиторії при формуванні рядка outbox означає, що **час береться в момент побудови мутації**, а не в **час доменної події** чи **коміту транзакції**. Це може призвести до:

- **Незбігу:** «occurred at» події може не збігатися з часом транзакції агрегату.
- **Порядку/узгодженості:** у розподілених сценаріях час з системного годинника для `created_at` може не відповідати реальному порядку комітів.
- **Тестів:** нестабільні тести, якщо «now» не контрольований (немає абстракції годинника).

**Що використовувати замість:**  
Використовувати **той самий час**, що й домен для переходу (наприклад, коли замовлення було завершено). Передавати цей час з use case в репозиторій або брати з агрегату/події:

- Передавати `occurredAt time.Time` з use case (який бере його з clock) у репо і використовувати для `created_at` (і за потреби в payload).
- Або брати час із **доменної події** (наприклад, `event.OccurredAt()`), щоб `created_at` рядка outbox збігався з часом події.

Отже: **для `created_at` рядка outbox використовувати час домену/події (або годинник use case), а не `time.Now()` у репо.**
