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
  - Нормативное требование S01-NS-4-4-1-A-A01: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-4-1-A-A01-02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-4-1-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.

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
- Раздел ТЗ: Структура АС в целом; связь PROPOSED.
- Нормативное положение: S01 §4.6.1 — Требования к структуре АС в целом; применимость положения оценивается отдельно.
- Статус сопоставления: GRACE_XML_PENDING.
- Раздел единой структуры ТЗ: 4.1 Структура и функционирование системы.
  - Нормативное требование S01-NS-4-6-1-A-A01: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-1-A-A01-02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-1-A-A01-03: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-1-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-1-A-A03: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-1-A-A03-02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-1-A-A03-03: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-1-A-A03-04: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-1-A-A04: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-1-A-A05: применимость UNRESOLVED, подтверждение UNCONFIRMED.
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
  - Нормативное требование S01-NS-4-4-2-A-A01: применимость UNRESOLVED, подтверждение UNCONFIRMED.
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
  - Нормативное требование S01-NS-4-4-2-A-A01: применимость UNRESOLVED, подтверждение UNCONFIRMED.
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
  - Нормативное требование S01-NS-4-4-2-A-A01: применимость UNRESOLVED, подтверждение UNCONFIRMED.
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
- Раздел ТЗ: Назначение АС; область применения; связь PROPOSED.
- Нормативное положение: S01 §4.4.2 — Назначение АС; применимость положения оценивается отдельно.
- Статус сопоставления: PARTIAL.
- Раздел единой структуры ТЗ: 2.2 Назначение и область применения.
  - Нормативное требование S01-NS-4-4-2-A-A01: применимость UNRESOLVED, подтверждение UNCONFIRMED.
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
  - Нормативное требование S01-NS-4-6-2-A-A01: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A02: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A03: применимость UNRESOLVED, подтверждение UNCONFIRMED.
  - Нормативное требование S01-NS-4-6-2-A-A04: применимость UNRESOLVED, подтверждение UNCONFIRMED.

