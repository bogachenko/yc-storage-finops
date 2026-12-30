# Реестр происхождения требований

Проект: YC Storage FinOps. Служебный артефакт трассировки; не является частью технического задания. ТЗ содержит ссылки на записи этого реестра.

## REQ-001 — Анализ расходов

Библиотека должна обеспечивать анализ расходов на Yandex Cloud Object Storage для понимания затрат на его использование.

- Пункты ТЗ: 2.1.1.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q1: Правильно ли, что основная бизнес-цель YC Storage FinOps — снижение расходов на Yandex Cloud Object Storage посредством анализа фактического потребления ресурсов и моделирования альтернативных вариантов хранения?
- Ответ ANS-001: Да в общем даже скорее просто хотя бы анализировать не обязательно с целью снижения расходов. Просто понимать какие расходы есть. ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: PROJECT_GOAL#GOAL-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Раздел ТЗ: Цели создания АС; показатели и критерии; связь PROPOSED.
- Нормативное положение: S01 §4.4.1 — Цели создания АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 2.1 Цели создания и показатели достижения целей.
  - Нормативное требование S01-NS-4-4-1-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-4-1-A-A01-02: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-4-1-A-A02: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-002 — Отсутствие изменения облачных ресурсов

Библиотека должна работать без изменения состояния облачных ресурсов.

- Пункты ТЗ: 4.1.1.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q2: Должна ли библиотека исключительно собирать данные, анализировать расходы и рассчитывать варианты оптимизации, не изменяя самостоятельно состояние облачных ресурсов?
- Ответ ANS-002: Да. ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Структура АС в целом; связь PROPOSED.
- Нормативное положение: S01 §4.6.1 — Требования к структуре АС в целом; применимость положения оценивается отдельно.
- Статус сопоставления: GRACE_XML_PENDING.
- Раздел единой структуры ТЗ: 4.1 Структура и функционирование системы.
  - Нормативное требование S01-NS-4-6-1-A-A01: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-1-A-A01-02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-1-A-A01-03: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-1-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-1-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-1-A-A03-02: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-1-A-A03-03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-1-A-A03-04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-1-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-1-A-A05: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-1-A-A06: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-1-A-A06-02: применимость UNRESOLVED, подтверждение UNCONFIRMED.

## REQ-003 — Анализ расходов Cloud Postbox

Библиотека должна обеспечивать анализ расходов на Yandex Cloud Cloud Postbox для понимания затрат на его использование.

- Пункты ТЗ: 2.2.1.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q3: Предлагаемая актуализация: расширить анализ расходов на Object Storage, Cloud Postbox и Data Streams; REQ-002 оставить без изменений — исключительно read-only; GOAL-001 расширить на все три поддерживаемых сервиса.
- Ответ ANS-003: Хорошо, давай Продолжение. ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: PROJECT_GOAL#GOAL-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Раздел ТЗ: Назначение АС; область применения; связь PROPOSED.
- Нормативное положение: S01 §4.4.2 — Назначение АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 2.2 Назначение и область применения.
  - Нормативное требование S01-NS-4-4-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-4-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.

## REQ-004 — Анализ расходов Data Streams

Библиотека должна обеспечивать анализ расходов на Yandex Cloud Data Streams для понимания затрат на его использование.

- Пункты ТЗ: 2.2.2.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q3: Предлагаемая актуализация: расширить анализ расходов на Object Storage, Cloud Postbox и Data Streams; REQ-002 оставить без изменений — исключительно read-only; GOAL-001 расширить на все три поддерживаемых сервиса.
- Ответ ANS-003: Хорошо, давай Продолжение. ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: PROJECT_GOAL#GOAL-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Раздел ТЗ: Назначение АС; область применения; связь PROPOSED.
- Нормативное положение: S01 §4.4.2 — Назначение АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 2.2 Назначение и область применения.
  - Нормативное требование S01-NS-4-4-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-4-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.

## REQ-005 — Анализ расходов Managed Service for YDB

Библиотека должна обеспечивать анализ расходов на Managed Service for YDB в Yandex Cloud для понимания затрат на его использование.

- Пункты ТЗ: 2.2.3.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q5: Уточнение области применения, инициированное пользователем: добавление Managed Service for YDB в README.
- Ответ ANS-004: Добавил **Managed Service for YDB** в [README.md](https://github.com/bogachenko/yc-storage-finops/blob/main/README.md?utm_source=chatgpt.com). ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: PROJECT_GOAL#GOAL-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Раздел ТЗ: Назначение АС; область применения; связь PROPOSED.
- Нормативное положение: S01 §4.4.2 — Назначение АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 2.2 Назначение и область применения.
  - Нормативное требование S01-NS-4-4-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-4-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.

## REQ-006 — Границы мониторинга сервисов

В текущей области применения библиотека должна ограничивать мониторинг сервисами Object Storage, Cloud Postbox, Data Streams и Managed Service for YDB.

- Пункты ТЗ: 2.2.4.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q4: Мониторинг количества API-запросов только для четырёх поддерживаемых сервисов или для всех сервисов Yandex Cloud, предоставляющих соответствующие метрики?
- Ответ ANS-005: Их там сотни, а то и тысячи.Мы будем пока только эти перечисленные мониторить ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Назначение АС; область применения; связь PROPOSED.
- Нормативное положение: S01 §4.4.2 — Назначение АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 2.2 Назначение и область применения.
  - Нормативное требование S01-NS-4-4-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-4-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.

## REQ-007 — Мониторинг количества API-запросов

Библиотека должна обеспечивать мониторинг количества API-запросов к поддерживаемым сервисам при наличии соответствующих метрик в официальных API Yandex Cloud.

- Пункты ТЗ: 4.2.1.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q4: Мониторинг количества API-запросов только для четырёх поддерживаемых сервисов или для всех сервисов Yandex Cloud, предоставляющих соответствующие метрики?
- Ответ ANS-005: Их там сотни, а то и тысячи.Мы будем пока только эти перечисленные мониторить ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-008 — Фактические расходы из биллинга

Библиотека должна получать фактические начисления за поддерживаемые сервисы непосредственно через официальный Yandex Cloud Billing Usage API, отличая их от собственных оценочных расчётов.

- Пункты ТЗ: 4.2.2.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q6: Должна ли библиотека получать фактические расходы непосредственно из биллинга Yandex Cloud, а не вычислять их самостоятельно на основании метрик потребления?
- Ответ ANS-006: Если такое API (или gRPC) Yandex Cloud есть и можно получить такие данные, то да. Поэтому **твоя задача** сейчас – это проверить. ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-009 — Детализация расходов

Библиотека должна предоставлять детализацию расходов поддерживаемых сервисов по платёжному аккаунту, облаку, каталогу, сервису, отдельному ресурсу и SKU в пределах данных, доступных из официального API.

- Пункты ТЗ: 4.2.3.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q7: Должна ли библиотека предоставлять расходы на уровнях платёжного аккаунта (в пределах поддерживаемых сервисов), облака, каталога, сервиса, отдельного ресурса и SKU при наличии соответствующих данных?
- Ответ ANS-007: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-010 — Структура начислений

Библиотека должна отдельно предоставлять стоимость до скидок, применённые скидки и итоговые начисления по данным биллинга.

- Пункты ТЗ: 4.2.4.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q8: Необходимо ли отдельно предоставлять стоимость до скидок, применённые скидки и итоговые начисления, если биллинг предоставляет такую детализацию?
- Ответ ANS-008: **твоя задача** сейчас – это проверить если биллинг предоставляет такую детализацию, то да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-011 — Форма программного изделия

Программное изделие должно представлять собой пакет языка Go, предназначенный для использования вызывающим кодом.

- Пункты ТЗ: 4.3.4.1.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q9: Должна ли библиотека поддерживать получение расходов и метрик потребления за произвольный заданный пользователем период в пределах истории, доступной через официальные API?
- Ответ ANS-009: это не нужно в рамках данного пакета, так как это требует хранения в БД. Это будет GoLang Package и в нем не будет никаких баз данных. Вся эта обязка будет у вызывающего кода. При необходимости. Как понял? ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: S01 §4.6.3.4 — Программное обеспечение; taxonomy support-software; связь PROPOSED.
- Нормативное положение: S01 §4.6.3.4 — Программное обеспечение АС; применимость положения оценивается отдельно.
- Статус сопоставления: SEPARATE_GRACE_ARTIFACT.
- Раздел единой структуры ТЗ: 4.3.4 Программное обеспечение.
  - Нормативное требование S01-NS-4-6-3-4-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-3-4-A-A01-02: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-3-4-A-A02: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-3-4-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-3-4-A-A04: применимость UNRESOLVED, подтверждение UNCONFIRMED.

## REQ-012 — Отсутствие собственной БД и накопления истории

Библиотека не должна использовать базы данных или самостоятельно хранить накопленную историю расходов и потребления; при необходимости хранение выполняет вызывающий код.

- Пункты ТЗ: 4.3.2.1.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q9: Должна ли библиотека поддерживать получение расходов и метрик потребления за произвольный заданный пользователем период в пределах истории, доступной через официальные API?
- Ответ ANS-009: это не нужно в рамках данного пакета, так как это требует хранения в БД. Это будет GoLang Package и в нем не будет никаких баз данных. Вся эта обязка будет у вызывающего кода. При необходимости. Как понял? ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: S01 §4.6.3.2 — Информационное обеспечение; taxonomy support-information; связь PROPOSED.
- Нормативное положение: S01 §4.6.3.2 — Информационное обеспечение АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.3.2 Информационное обеспечение.
  - Нормативное требование S01-NS-4-6-3-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-3-2-A-A01-02: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-3-2-A-A01-03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-3-2-A-A02: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-3-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-3-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-3-2-A-A04-02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-3-2-A-A05: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-3-2-A-A06: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-3-2-A-A07: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-3-2-A-A07-02: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-3-2-A-A07-03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-3-2-A-A07-04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-013 — Чтение облачной истории

Библиотека должна получать расходы и метрики потребления за указанный вызывающим кодом период в пределах истории, доступной через официальные API Yandex Cloud, без накопления собственной истории.

- Пункты ТЗ: 4.2.5.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q10: Оставляем возможность получения данных за указанный период непосредственно из Yandex Cloud API, без их сохранения внутри пакета?
- Ответ ANS-010: да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q9: Должна ли библиотека поддерживать получение расходов и метрик потребления за произвольный заданный пользователем период в пределах истории, доступной через официальные API?
- Ответ ANS-009: это не нужно в рамках данного пакета, так как это требует хранения в БД. Это будет GoLang Package и в нем не будет никаких баз данных. Вся эта обязка будет у вызывающего кода. При необходимости. Как понял? ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-014 — Получение актуальных тарифов

Библиотека должна получать актуальные тарифы поддерживаемых сервисов из официального Yandex Cloud API без жёсткого задания цен в исходном коде.

- Пункты ТЗ: 4.2.6.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q11: Получаем тарифы непосредственно через официальный API, без жёстко заданных цен в исходном коде библиотеки?
- Ответ ANS-011: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-015 — Границы собираемых метрик

Библиотека должна ограничивать сбор метрик показателями, необходимыми для финансовой аналитики, без полноценного мониторинга производительности и работоспособности сервисов.

- Пункты ТЗ: 4.2.7.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q12: Ограничиваемся показателями, необходимыми для финансовой аналитики, без полноценного мониторинга производительности и работоспособности сервисов?
- Ответ ANS-012: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-016 — Использование бесплатных объёмов

Библиотека должна рассчитывать использованные и оставшиеся бесплатные объёмы потребления с учётом официальных правил тарификации, периода действия и области применения соответствующего лимита.

- Пункты ТЗ: 4.2.8.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q13: Должна ли библиотека рассчитывать величину использованного и оставшегося бесплатного объёма с учётом правил тарификации каждого сервиса?
- Ответ ANS-013: Да, С учетом периода, потому что период не месяц, скорее всего, а от момента оплаты, **это нужно также перепроверить**. ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-017 — Исключение Monium

Библиотека не должна обращаться к API Monium (Yandex Monitoring); данные финансовой аналитики должны получаться через официальные API биллинга и четырёх поддерживаемых сервисов.

- Пункты ТЗ: 4.2.9.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q16: Предлагаю пока исключить Monium и сначала установить, какие необходимые показатели невозможно получить через Billing API и API четырёх сервисов.
- Ответ ANS-016: Конечно, исключить. Давай установи какие невозможно получить показатели. ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-018 — Границы доступных показателей

Библиотека не должна предоставлять функции получения показателей, получение которых принципиально не поддерживается согласованными источниками данных.

- Пункты ТЗ: 4.2.10.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q17: Уточнение Q14 после обсуждения: если API принципиально не предоставляет показатель, не реализуем его получение; если API возвращает ноль, возвращаем 0; если успешный ответ не содержит необязательного значения, сохраняем отсутствие согласно семантике API; при ошибке запроса, тайм-ауте или разрыве соединения возвращаем error. Универсальная система статусов не нужна. Согласовано?
- Ответ ANS-017: Хорошо, утверждаю. ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-019 — Различение отсутствия и нулевого значения

При успешном ответе API библиотека должна сохранять различие между отсутствующим значением и фактическим нулём согласно семантике конкретного API, без введения универсальной системы статусов.

- Пункты ТЗ: 4.2.11.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q17: Уточнение Q14 после обсуждения: если API принципиально не предоставляет показатель, не реализуем его получение; если API возвращает ноль, возвращаем 0; если успешный ответ не содержит необязательного значения, сохраняем отсутствие согласно семантике API; при ошибке запроса, тайм-ауте или разрыве соединения возвращаем error. Универсальная система статусов не нужна. Согласовано?
- Ответ ANS-017: Хорошо, утверждаю. ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-020 — Возврат ошибок API

При неуспешном запросе к API, включая тайм-аут и разрыв соединения, библиотека должна возвращать ошибку стандартными механизмами Go, не выдавая отсутствие результата за фактическое значение.

- Пункты ТЗ: 4.2.12.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q17: Уточнение Q14 после обсуждения: если API принципиально не предоставляет показатель, не реализуем его получение; если API возвращает ноль, возвращаем 0; если успешный ответ не содержит необязательного значения, сохраняем отсутствие согласно семантике API; при ошибке запроса, тайм-ауте или разрыве соединения возвращаем error. Универсальная система статусов не нужна. Согласовано?
- Ответ ANS-017: Хорошо, утверждаю. ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-021 — Исключение операций с пользовательскими данными

При сборе финансовой статистики библиотека должна использовать Billing API и API управления поддерживаемыми ресурсами, не скачивая содержимое объектов, не читая сообщения из потоков и не выполняя YQL-запросы к пользовательским базам данных.

- Пункты ТЗ: 4.2.13.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q18: Уточнение Q15: исключаем заведомо тарифицируемые операции с пользовательскими данными из процесса сбора финансовой статистики и не реализуем отдельный калькулятор стоимости работы самой библиотеки? Получаем информацию через Billing API и API управления ресурсами, не скачиваем объекты, не читаем сообщения из потоков и не выполняем YQL-запросы к пользовательским базам данных.
- Ответ ANS-018: ДА ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-022 — Отсутствие калькулятора расходов на работу библиотеки

Библиотека не должна реализовывать отдельный калькулятор оценочной стоимости собственных запросов к облачным API.

- Пункты ТЗ: 4.2.14.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q18: Уточнение Q15: исключаем заведомо тарифицируемые операции с пользовательскими данными из процесса сбора финансовой статистики и не реализуем отдельный калькулятор стоимости работы самой библиотеки? Получаем информацию через Billing API и API управления ресурсами, не скачиваем объекты, не читаем сообщения из потоков и не выполняем YQL-запросы к пользовательским базам данных.
- Ответ ANS-018: ДА ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-023 — Прогноз месячных расходов

Библиотека должна по запросу вызывающего кода рассчитывать оценочный прогноз итоговых расходов поддерживаемых сервисов до конца текущего календарного месяца по фактическому потреблению с начала месяца, учитывая бесплатные объёмы, ступенчатые тарифы и действующие скидки при наличии соответствующих данных.

- Пункты ТЗ: 4.2.15.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q19: Прогноз итоговых расходов до конца текущего календарного месяца по фактическому потреблению с начала месяца, с учётом доступных данных о бесплатных объёмах, ступенчатых тарифах и скидках; по запросу вызывающего кода, без фоновых вычислений и собственной БД?
- Ответ ANS-019: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-024 — Расчёт заданного сценария

Библиотека должна рассчитывать оценочную стоимость заданного вызывающим кодом сценария потребления поддерживаемых сервисов по соответствующим тарифам независимо от фактического потребления и наличия моделируемых облачных ресурсов.

- Пункты ТЗ: 4.2.16.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q20: Расчёт стоимости произвольного сценария использования ресурсов по параметрам вызывающего кода независимо от фактического потребления и наличия соответствующих ресурсов?
- Ответ ANS-020: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-025 — Исключение специализированного сравнения классов хранения

Специализированное сравнение классов Object Storage STANDARD, COLD и ICE, включая расчёт точки безубыточности перехода, не входит в согласованную область функциональности библиотеки.

- Пункты ТЗ: 4.2.17.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q21: Специализированное сравнение полной стоимости классов STANDARD, COLD и ICE с учётом срока хранения, операций, извлечения, трафика, минимального срока и переходов, с расчётом точки безубыточности?
- Ответ ANS-021: Нет ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-026 — Исключение моделирования политик жизненного цикла

Моделирование стоимости политик ротации, переходов между классами и удаления объектов Object Storage не входит в согласованную область функциональности библиотеки.

- Пункты ТЗ: 4.2.18.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q22: Моделирование расходов различных политик ротации и удаления объектов Object Storage без изменения действующих Lifecycle Rules?
- Ответ ANS-022: Нет ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-013; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-027 — Исключение специализированного сравнения режимов Data Streams

Специализированное сравнение стоимости режимов Provisioned и On-demand Data Streams не входит в согласованную область функциональности библиотеки.

- Пункты ТЗ: 4.2.19.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q23: Специализированное сравнение стоимости Provisioned и On-demand Data Streams при одинаковом сценарии потребления?
- Ответ ANS-023: Нет ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-014; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-028 — Исключение специализированного сравнения режимов YDB

Специализированное сравнение стоимости режимов Serverless и Dedicated Managed Service for YDB не входит в согласованную область функциональности библиотеки.

- Пункты ТЗ: 4.2.20.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q24: Специализированное сравнение стоимости Serverless и Dedicated YDB по заданному потреблению RU, объёму хранения и конфигурации выделенных ресурсов?
- Ответ ANS-024: Нет ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-015; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-029 — Учётные данные от вызывающего кода

Библиотека должна получать готовые учётные данные либо поставщика учётных данных от вызывающего кода, оставляя ответственность за получение и обновление токенов вызывающему коду и не реализуя собственной системы управления учётными данными.

- Пункты ТЗ: 4.2.21.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q25: Передаёт ли вызывающий код библиотеке готовые учётные данные или поставщика учётных данных, самостоятельно отвечая за получение и обновление токенов, без собственной системы управления учётными данными?
- Ответ ANS-025: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-016; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-030 — Доступ без административных прав

Для выполнения согласованных функций библиотека не должна требовать административных прав; достаточно прав чтения, необходимых для соответствующих официальных API.

- Пункты ТЗ: 4.2.22.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q26: Должна ли библиотека работать без административных прав и самостоятельно не назначать и не изменять роли?
- Ответ ANS-026: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-017; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-031 — Запрет изменения ролей

Библиотека не должна самостоятельно назначать или изменять роли доступа.

- Пункты ТЗ: 4.2.23.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q26: Должна ли библиотека работать без административных прав и самостоятельно не назначать и не изменять роли?
- Ответ ANS-026: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-018; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-032 — Конфигурация через программный интерфейс

Библиотека должна получать конфигурацию через программный интерфейс от вызывающего кода, не читая самостоятельно конфигурационные файлы, переменные окружения и профили YC CLI.

- Пункты ТЗ: 4.2.24.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q27: Должна ли вся конфигурация передаваться вызывающим кодом через программный интерфейс Go-пакета, без самостоятельного чтения конфигурационных файлов, переменных окружения и профилей YC CLI?
- Ответ ANS-027: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-019; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-033 — Изоляция экземпляров клиента

Библиотека должна позволять одновременно использовать независимые экземпляры клиента с различными учётными данными и платёжными аккаунтами без глобального состояния и общей конфигурации на уровне пакета.

- Пункты ТЗ: 4.2.25.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q28: Должна ли библиотека позволять вызывающему коду одновременно использовать несколько независимых экземпляров клиента с различными учётными данными и платёжными аккаунтами, без глобального состояния и общей конфигурации на уровне пакета?
- Ответ ANS-028: Да

Вообще пакет должен быть максимально чистым ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: ACTOR#ACTOR-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-020; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-034 — Десятичная точность финансовых вычислений

Библиотека должна сохранять доступную десятичную точность денежных величин и промежуточных вычислений без преждевременного округления для отображения; округление для отображения выполняет вызывающий код.

- Пункты ТЗ: 4.2.26.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q29: Сохраняем полную доступную десятичную точность денежных величин и промежуточных вычислений, оставляя округление для отображения вызывающему коду?
- Ответ ANS-029: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-021; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-035 — Сохранение исходной валюты

Библиотека должна возвращать денежные значения в исходной валюте вместе с её кодом, не выполняя автоматическую конвертацию валют.

- Пункты ТЗ: 4.2.27.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q30: Возвращаем денежные значения в исходной валюте вместе с её кодом, без автоматической конвертации валют?
- Ответ ANS-030: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-022; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-036 — Семантика единиц потребления

Библиотека должна сохранять исходные единицы потребления и при расчёте стоимости выполнять необходимые преобразования согласно официальным правилам тарификации, не смешивая несопоставимые единицы измерения.

- Пункты ТЗ: 4.2.28.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q31: Сохраняем исходные единицы потребления, выполняя необходимые преобразования при расчёте стоимости согласно официальным правилам тарификации?
- Ответ ANS-031: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-023; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-037 — Применимость тарифа по периоду

При оценочных расчётах библиотека должна применять тарифы, действующие в соответствующем периоде потребления.

- Пункты ТЗ: 4.2.29.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q32: При оценочных расчётах используем тарифы, действующие в соответствующем периоде потребления, а не всегда последние актуальные цены?
- Ответ ANS-032: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-024; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-038 — Сохранение фактических начислений

Библиотека должна возвращать фактические начисления согласно данным Billing API на момент запроса без самостоятельной корректировки полученных начислений.

- Пункты ТЗ: 4.2.30.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q33: Возвращаем начисления в том виде, в котором они получены из Billing API на момент запроса, без самостоятельной корректировки фактических расходов?
- Ответ ANS-033: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-025; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-039 — Финансовые вычисления без сетевых запросов

Функции финансовых расчётов библиотеки должны выполняться без сетевых запросов, если все необходимые тарифы, параметры потребления и скидки предоставлены вызывающим кодом.

- Пункты ТЗ: 4.2.31.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q34: Должны ли функции финансовых расчётов иметь возможность работать без сетевых запросов, если все необходимые тарифы, параметры потребления и скидки уже переданы вызывающим кодом? Расчётные функции должны быть детерминированными: одинаковые входные данные дают одинаковый результат.
- Ответ ANS-034: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-026; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-040 — Детерминированность финансовых расчётов

Функции финансовых расчётов библиотеки должны возвращать одинаковый результат при одинаковых входных данных.

- Пункты ТЗ: 4.2.32.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q34: Должны ли функции финансовых расчётов иметь возможность работать без сетевых запросов, если все необходимые тарифы, параметры потребления и скидки уже переданы вызывающим кодом? Расчётные функции должны быть детерминированными: одинаковые входные данные дают одинаковый результат.
- Ответ ANS-034: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-027; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-041 — Контекст сетевых операций

Все публичные методы библиотеки, выполняющие сетевые запросы, должны принимать context.Context и учитывать отмену операций и сроки их выполнения, заданные вызывающим кодом.

- Пункты ТЗ: 4.2.33.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q35: Должны ли все публичные методы, выполняющие сетевые запросы, принимать context.Context, чтобы вызывающий код мог управлять отменой операций и сроками их выполнения?
- Ответ ANS-035: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-028; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-042 — Соблюдение ограничений частоты API

Библиотека должна обеспечивать соблюдение ограничений частоты запросов официальных API посредством управляемого ограничителя без глобального состояния пакета.

- Пункты ТЗ: 4.2.34.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q36: Должна ли библиотека соблюдать ограничения API посредством управляемого ограничения частоты запросов, без глобального состояния пакета? Предусмотреть возможность передачи общего ограничителя запросов вызывающим кодом для нескольких экземпляров клиента.
- Ответ ANS-036: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-029; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-043 — Общий ограничитель запросов

Библиотека должна позволять вызывающему коду передавать общий ограничитель частоты запросов нескольким экземплярам клиента.

- Пункты ТЗ: 4.2.35.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q36: Должна ли библиотека соблюдать ограничения API посредством управляемого ограничения частоты запросов, без глобального состояния пакета? Предусмотреть возможность передачи общего ограничителя запросов вызывающим кодом для нескольких экземпляров клиента.
- Ответ ANS-036: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-030; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-044 — Ограниченные повторы запросов

Библиотека должна выполнять ограниченное количество автоматических повторных сетевых запросов при временных ошибках с возможностью настройки и отключения повторов вызывающим кодом.

- Пункты ТЗ: 4.2.36.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q37: Должна ли библиотека выполнять ограниченное количество автоматических повторных запросов при временных ошибках с возможностью настройки и отключения повторов вызывающим кодом? Без бесконечных повторов.
- Ответ ANS-037: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-031; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-045 — Безопасные конкурентные вызовы

Один экземпляр клиента библиотеки должен поддерживать безопасные одновременные вызовы из нескольких goroutine без гонок данных с соблюдением ограничений API.

- Пункты ТЗ: 4.2.37.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q38: Должен ли один экземпляр клиента поддерживать безопасные одновременные вызовы из нескольких goroutine? С соблюдением ограничений API и без гонок данных.
- Ответ ANS-038: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-032; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-046 — Отсутствие внутреннего кеширования финансовых данных

Библиотека не должна самостоятельно кешировать тарифы, статистику и ответы API; кеширование и управление актуальностью сохранённых данных остаются ответственностью вызывающего кода.

- Пункты ТЗ: 4.2.38.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q39: Оставляем кеширование тарифов, статистики и ответов API полностью вызывающему коду? Не вводить скрытое кеширование и самостоятельное управление актуальностью финансовых данных.
- Ответ ANS-039: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-033; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-047 — Логирование у вызывающего кода

Библиотека не должна самостоятельно записывать журналы в stdout, stderr или файлы; результаты и ошибки возвращаются вызывающему коду, который отвечает за логирование.

- Пункты ТЗ: 4.2.39.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q40: Исключаем самостоятельное логирование библиотеки в stdout, stderr и файлы? Возвращаем результаты и ошибки, а вызывающий код самостоятельно решает, что и куда записывать.
- Ответ ANS-040: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-034; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-048 — Объём хранения Object Storage

Библиотека должна предоставлять объём хранения Object Storage при наличии соответствующих данных в согласованных официальных API.

- Пункты ТЗ: 4.2.40.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q42: Утверждаем перечень финансовых показателей с учётом доступности через согласованные API: Object Storage — объём хранения, количество объектов, распределение по классам, тарифицируемые операции, трафик; Cloud Postbox — количество писем, бесплатный лимит, расходы; Data Streams — конфигурация потоков, тарифицируемое потребление, бесплатные лимиты, расходы; YDB — конфигурация баз, RU, объём хранения, тарифицируемый трафик, бесплатные лимиты, расходы?
- Ответ ANS-042: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-049 — Количество объектов Object Storage

Библиотека должна предоставлять количество объектов Object Storage при наличии соответствующих данных в согласованных официальных API.

- Пункты ТЗ: 4.2.41.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q42: Утверждаем перечень финансовых показателей с учётом доступности через согласованные API: Object Storage — объём хранения, количество объектов, распределение по классам, тарифицируемые операции, трафик; Cloud Postbox — количество писем, бесплатный лимит, расходы; Data Streams — конфигурация потоков, тарифицируемое потребление, бесплатные лимиты, расходы; YDB — конфигурация баз, RU, объём хранения, тарифицируемый трафик, бесплатные лимиты, расходы?
- Ответ ANS-042: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-050 — Распределение хранения по классам

Библиотека должна предоставлять распределение объёма хранения Object Storage по классам хранения при наличии соответствующих данных в согласованных официальных API.

- Пункты ТЗ: 4.2.42.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q42: Утверждаем перечень финансовых показателей с учётом доступности через согласованные API: Object Storage — объём хранения, количество объектов, распределение по классам, тарифицируемые операции, трафик; Cloud Postbox — количество писем, бесплатный лимит, расходы; Data Streams — конфигурация потоков, тарифицируемое потребление, бесплатные лимиты, расходы; YDB — конфигурация баз, RU, объём хранения, тарифицируемый трафик, бесплатные лимиты, расходы?
- Ответ ANS-042: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-051 — Тарифицируемые операции Object Storage

Библиотека должна предоставлять сведения о тарифицируемых операциях Object Storage при наличии соответствующих данных в согласованных официальных API.

- Пункты ТЗ: 4.2.43.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q42: Утверждаем перечень финансовых показателей с учётом доступности через согласованные API: Object Storage — объём хранения, количество объектов, распределение по классам, тарифицируемые операции, трафик; Cloud Postbox — количество писем, бесплатный лимит, расходы; Data Streams — конфигурация потоков, тарифицируемое потребление, бесплатные лимиты, расходы; YDB — конфигурация баз, RU, объём хранения, тарифицируемый трафик, бесплатные лимиты, расходы?
- Ответ ANS-042: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-052 — Трафик Object Storage

Библиотека должна предоставлять сведения о сетевом трафике Object Storage при наличии соответствующих данных в согласованных официальных API.

- Пункты ТЗ: 4.2.44.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q42: Утверждаем перечень финансовых показателей с учётом доступности через согласованные API: Object Storage — объём хранения, количество объектов, распределение по классам, тарифицируемые операции, трафик; Cloud Postbox — количество писем, бесплатный лимит, расходы; Data Streams — конфигурация потоков, тарифицируемое потребление, бесплатные лимиты, расходы; YDB — конфигурация баз, RU, объём хранения, тарифицируемый трафик, бесплатные лимиты, расходы?
- Ответ ANS-042: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-053 — Потребление писем Cloud Postbox

Библиотека должна предоставлять количество писем Cloud Postbox при наличии соответствующих данных в согласованных официальных API.

- Пункты ТЗ: 4.2.45.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q42: Утверждаем перечень финансовых показателей с учётом доступности через согласованные API: Object Storage — объём хранения, количество объектов, распределение по классам, тарифицируемые операции, трафик; Cloud Postbox — количество писем, бесплатный лимит, расходы; Data Streams — конфигурация потоков, тарифицируемое потребление, бесплатные лимиты, расходы; YDB — конфигурация баз, RU, объём хранения, тарифицируемый трафик, бесплатные лимиты, расходы?
- Ответ ANS-042: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-054 — Конфигурация потоков Data Streams

Библиотека должна предоставлять конфигурацию потоков Data Streams при наличии соответствующих данных в согласованных официальных API.

- Пункты ТЗ: 4.2.46.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q42: Утверждаем перечень финансовых показателей с учётом доступности через согласованные API: Object Storage — объём хранения, количество объектов, распределение по классам, тарифицируемые операции, трафик; Cloud Postbox — количество писем, бесплатный лимит, расходы; Data Streams — конфигурация потоков, тарифицируемое потребление, бесплатные лимиты, расходы; YDB — конфигурация баз, RU, объём хранения, тарифицируемый трафик, бесплатные лимиты, расходы?
- Ответ ANS-042: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-055 — Тарифицируемое потребление Data Streams

Библиотека должна предоставлять сведения о тарифицируемом потреблении Data Streams при наличии соответствующих данных в согласованных официальных API.

- Пункты ТЗ: 4.2.47.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q42: Утверждаем перечень финансовых показателей с учётом доступности через согласованные API: Object Storage — объём хранения, количество объектов, распределение по классам, тарифицируемые операции, трафик; Cloud Postbox — количество писем, бесплатный лимит, расходы; Data Streams — конфигурация потоков, тарифицируемое потребление, бесплатные лимиты, расходы; YDB — конфигурация баз, RU, объём хранения, тарифицируемый трафик, бесплатные лимиты, расходы?
- Ответ ANS-042: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-056 — Конфигурация баз YDB

Библиотека должна предоставлять конфигурацию баз Managed Service for YDB при наличии соответствующих данных в согласованных официальных API.

- Пункты ТЗ: 4.2.48.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q42: Утверждаем перечень финансовых показателей с учётом доступности через согласованные API: Object Storage — объём хранения, количество объектов, распределение по классам, тарифицируемые операции, трафик; Cloud Postbox — количество писем, бесплатный лимит, расходы; Data Streams — конфигурация потоков, тарифицируемое потребление, бесплатные лимиты, расходы; YDB — конфигурация баз, RU, объём хранения, тарифицируемый трафик, бесплатные лимиты, расходы?
- Ответ ANS-042: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-057 — Потребление RU YDB

Библиотека должна предоставлять потребление Request Units (RU) Managed Service for YDB при наличии соответствующих данных в согласованных официальных API.

- Пункты ТЗ: 4.2.49.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q42: Утверждаем перечень финансовых показателей с учётом доступности через согласованные API: Object Storage — объём хранения, количество объектов, распределение по классам, тарифицируемые операции, трафик; Cloud Postbox — количество писем, бесплатный лимит, расходы; Data Streams — конфигурация потоков, тарифицируемое потребление, бесплатные лимиты, расходы; YDB — конфигурация баз, RU, объём хранения, тарифицируемый трафик, бесплатные лимиты, расходы?
- Ответ ANS-042: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-058 — Объём хранения YDB

Библиотека должна предоставлять объём хранения Managed Service for YDB при наличии соответствующих данных в согласованных официальных API.

- Пункты ТЗ: 4.2.50.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q42: Утверждаем перечень финансовых показателей с учётом доступности через согласованные API: Object Storage — объём хранения, количество объектов, распределение по классам, тарифицируемые операции, трафик; Cloud Postbox — количество писем, бесплатный лимит, расходы; Data Streams — конфигурация потоков, тарифицируемое потребление, бесплатные лимиты, расходы; YDB — конфигурация баз, RU, объём хранения, тарифицируемый трафик, бесплатные лимиты, расходы?
- Ответ ANS-042: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-059 — Тарифицируемый трафик YDB

Библиотека должна предоставлять сведения о тарифицируемом сетевом трафике Managed Service for YDB при наличии соответствующих данных в согласованных официальных API.

- Пункты ТЗ: 4.2.51.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q42: Утверждаем перечень финансовых показателей с учётом доступности через согласованные API: Object Storage — объём хранения, количество объектов, распределение по классам, тарифицируемые операции, трафик; Cloud Postbox — количество писем, бесплатный лимит, расходы; Data Streams — конфигурация потоков, тарифицируемое потребление, бесплатные лимиты, расходы; YDB — конфигурация баз, RU, объём хранения, тарифицируемый трафик, бесплатные лимиты, расходы?
- Ответ ANS-042: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-060 — Область гарантии ограничения частоты

Гарантия соблюдения ограничений частоты запросов распространяется на запросы библиотеки, проходящие через один и тот же управляемый ограничитель, включая повторные запросы.

- Пункты ТЗ: 4.2.52.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q43: Библиотека гарантирует соблюдение ограничений для запросов, проходящих через общий ограничитель. Координация сторонних приложений и процессов, использующих тот же IP-адрес, остаётся ответственностью вызывающего кода?
- Ответ ANS-043: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-035; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

## REQ-061 — Координация внешних запросов

Координация запросов сторонних приложений и процессов, использующих тот же IP-адрес и не проходящих через общий ограничитель библиотеки, остаётся ответственностью вызывающего кода.

- Пункты ТЗ: 4.2.53.
- Сессия: storage-finops-001 ([файл](../../.reqweaver/interviews/storage-finops-001.json)).
- Вопрос Q43: Библиотека гарантирует соблюдение ограничений для запросов, проходящих через общий ограничитель. Координация сторонних приложений и процессов, использующих тот же IP-адрес, остаётся ответственностью вызывающего кода?
- Ответ ANS-043: Да ([сессия storage-finops-001](../../.reqweaver/interviews/storage-finops-001.json)).
- Представлено в RequirementsAnalysis: CONSTRAINT#CONSTRAINT-036; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-001; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-002; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-003; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-004; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-005; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-006; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-007; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-008; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-009; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-010; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-011; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-012; связь CONFIRMED.
- Представлено в RequirementsAnalysis: USE_CASE#UC-013; связь CONFIRMED.
- Раздел ТЗ: Функции и задачи АС; сопоставить с S02 §2.4.1; связь PROPOSED.
- Нормативное положение: S01 §4.6.2 — Требования к функциям (задачам), выполняемым АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 4.2 Функции и задачи.
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение PENDING_CONFIRMATION.

