# Техническое задание

**Объект разработки:** YC Storage FinOps

**Статус:** рабочий проект; документ не утверждён.

**Нормативная основа:** ГОСТ 34.602-2020 и ГОСТ 19.201-78. Нормативные положения и их применимость отслеживаются в ReqWeaver.

**Происхождение требований:** [отдельный реестр трассировки](provenance.md).

<!-- reqweaver:sections:start -->
<!-- reqweaver:section:start id="TA-01" -->
## 1. Общие сведения

### 1.1 Наименование

YC Storage FinOps

### 1.2 Нормативные документы

- ГОСТ 34.602-2020 — Информационные технологии. Комплекс стандартов на автоматизированные системы. Техническое задание на создание автоматизированной системы
- ГОСТ 19.201-78 — Единая система программной документации. Техническое задание. Требования к содержанию и оформлению

<!-- reqweaver:section:end id="TA-01" -->

<!-- reqweaver:section:start id="TA-02" -->
## 2. Цели и назначение

<!-- reqweaver:section:end id="TA-02" -->

<!-- reqweaver:section:start id="TA-02.1" -->
### 2.1. Цели создания и показатели достижения целей

**2.1.1.** Библиотека должна обеспечивать анализ расходов на Yandex Cloud Object Storage для понимания затрат на его использование. [REQ-001](provenance.md#req-001)

<!-- reqweaver:section:end id="TA-02.1" -->

<!-- reqweaver:section:start id="TA-02.2" -->
### 2.2. Назначение и область применения

**2.2.1.** Библиотека должна обеспечивать анализ расходов на Yandex Cloud Cloud Postbox для понимания затрат на его использование. [REQ-003](provenance.md#req-003)

**2.2.2.** Библиотека должна обеспечивать анализ расходов на Yandex Cloud Data Streams для понимания затрат на его использование. [REQ-004](provenance.md#req-004)

**2.2.3.** Библиотека должна обеспечивать анализ расходов на Managed Service for YDB в Yandex Cloud для понимания затрат на его использование. [REQ-005](provenance.md#req-005)

**2.2.4.** В текущей области применения библиотека должна ограничивать мониторинг сервисами Object Storage, Cloud Postbox, Data Streams и Managed Service for YDB. [REQ-006](provenance.md#req-006)

<!-- reqweaver:section:end id="TA-02.2" -->

<!-- reqweaver:section:start id="TA-03" -->
## 3. Характеристика объекта автоматизации и условия эксплуатации

<!-- reqweaver:section:end id="TA-03" -->

<!-- reqweaver:section:start id="TA-04" -->
## 4. Требования к системе и программному изделию

<!-- reqweaver:section:end id="TA-04" -->

<!-- reqweaver:section:start id="TA-04.1" -->
### 4.1. Структура и функционирование системы

**4.1.1.** Библиотека должна работать без изменения состояния облачных ресурсов. [REQ-002](provenance.md#req-002)

<!-- reqweaver:section:end id="TA-04.1" -->

<!-- reqweaver:section:start id="TA-04.2" -->
### 4.2. Функции и задачи

**4.2.1.** Библиотека должна обеспечивать мониторинг количества API-запросов к поддерживаемым сервисам при наличии соответствующих метрик в официальных API Yandex Cloud. [REQ-007](provenance.md#req-007)

**4.2.2.** Библиотека должна получать фактические начисления за поддерживаемые сервисы непосредственно через официальный Yandex Cloud Billing Usage API, отличая их от собственных оценочных расчётов. [REQ-008](provenance.md#req-008)

**4.2.3.** Библиотека должна предоставлять детализацию расходов поддерживаемых сервисов по платёжному аккаунту, облаку, каталогу, сервису, отдельному ресурсу и SKU в пределах данных, доступных из официального API. [REQ-009](provenance.md#req-009)

**4.2.4.** Библиотека должна отдельно предоставлять стоимость до скидок, применённые скидки и итоговые начисления по данным биллинга. [REQ-010](provenance.md#req-010)

**4.2.5.** Библиотека должна получать расходы и метрики потребления за указанный вызывающим кодом период в пределах истории, доступной через официальные API Yandex Cloud, без накопления собственной истории. [REQ-013](provenance.md#req-013)

**4.2.6.** Библиотека должна получать актуальные тарифы поддерживаемых сервисов из официального Yandex Cloud API без жёсткого задания цен в исходном коде. [REQ-014](provenance.md#req-014)

**4.2.7.** Библиотека должна ограничивать сбор метрик показателями, необходимыми для финансовой аналитики, без полноценного мониторинга производительности и работоспособности сервисов. [REQ-015](provenance.md#req-015)

**4.2.8.** Библиотека должна рассчитывать использованные и оставшиеся бесплатные объёмы потребления с учётом официальных правил тарификации, периода действия и области применения соответствующего лимита. [REQ-016](provenance.md#req-016)

**4.2.9.** Библиотека не должна обращаться к API Monium (Yandex Monitoring); данные финансовой аналитики должны получаться через официальные API биллинга и четырёх поддерживаемых сервисов. [REQ-017](provenance.md#req-017)

**4.2.10.** Библиотека не должна предоставлять функции получения показателей, получение которых принципиально не поддерживается согласованными источниками данных. [REQ-018](provenance.md#req-018)

**4.2.11.** При успешном ответе API библиотека должна сохранять различие между отсутствующим значением и фактическим нулём согласно семантике конкретного API, без введения универсальной системы статусов. [REQ-019](provenance.md#req-019)

**4.2.12.** При неуспешном запросе к API, включая тайм-аут и разрыв соединения, библиотека должна возвращать ошибку стандартными механизмами Go, не выдавая отсутствие результата за фактическое значение. [REQ-020](provenance.md#req-020)

<!-- reqweaver:section:end id="TA-04.2" -->

<!-- reqweaver:section:start id="TA-04.3" -->
### 4.3. Виды обеспечения

<!-- reqweaver:section:end id="TA-04.3" -->

<!-- reqweaver:section:start id="TA-04.3.1" -->
#### 4.3.1. Математическое обеспечение

<!-- reqweaver:section:end id="TA-04.3.1" -->

<!-- reqweaver:section:start id="TA-04.3.2" -->
#### 4.3.2. Информационное обеспечение

**4.3.2.1.** Библиотека не должна использовать базы данных или самостоятельно хранить накопленную историю расходов и потребления; при необходимости хранение выполняет вызывающий код. [REQ-012](provenance.md#req-012)

<!-- reqweaver:section:end id="TA-04.3.2" -->

<!-- reqweaver:section:start id="TA-04.3.3" -->
#### 4.3.3. Лингвистическое обеспечение

<!-- reqweaver:section:end id="TA-04.3.3" -->

<!-- reqweaver:section:start id="TA-04.3.4" -->
#### 4.3.4. Программное обеспечение

**4.3.4.1.** Программное изделие должно представлять собой пакет языка Go, предназначенный для использования вызывающим кодом. [REQ-011](provenance.md#req-011)

<!-- reqweaver:section:end id="TA-04.3.4" -->

<!-- reqweaver:section:start id="TA-04.3.5" -->
#### 4.3.5. Техническое обеспечение

<!-- reqweaver:section:end id="TA-04.3.5" -->

<!-- reqweaver:section:start id="TA-04.3.6" -->
#### 4.3.6. Метрологическое обеспечение

<!-- reqweaver:section:end id="TA-04.3.6" -->

<!-- reqweaver:section:start id="TA-04.3.7" -->
#### 4.3.7. Организационное обеспечение

<!-- reqweaver:section:end id="TA-04.3.7" -->

<!-- reqweaver:section:start id="TA-04.3.8" -->
#### 4.3.8. Методическое обеспечение

<!-- reqweaver:section:end id="TA-04.3.8" -->

<!-- reqweaver:section:start id="TA-04.4" -->
### 4.4. Общие технические требования

<!-- reqweaver:section:end id="TA-04.4" -->

<!-- reqweaver:section:start id="TA-04.4.1" -->
#### 4.4.1. Персонал и пользователи

<!-- reqweaver:section:end id="TA-04.4.1" -->

<!-- reqweaver:section:start id="TA-04.4.2" -->
#### 4.4.2. Показатели назначения

<!-- reqweaver:section:end id="TA-04.4.2" -->

<!-- reqweaver:section:start id="TA-04.4.3" -->
#### 4.4.3. Надёжность

<!-- reqweaver:section:end id="TA-04.4.3" -->

<!-- reqweaver:section:start id="TA-04.4.4" -->
#### 4.4.4. Безопасность

<!-- reqweaver:section:end id="TA-04.4.4" -->

<!-- reqweaver:section:start id="TA-04.4.5" -->
#### 4.4.5. Эргономика и техническая эстетика

<!-- reqweaver:section:end id="TA-04.4.5" -->

<!-- reqweaver:section:start id="TA-04.4.6" -->
#### 4.4.6. Транспортабельность

<!-- reqweaver:section:end id="TA-04.4.6" -->

<!-- reqweaver:section:start id="TA-04.4.7" -->
#### 4.4.7. Эксплуатация, обслуживание, ремонт и хранение

<!-- reqweaver:section:end id="TA-04.4.7" -->

<!-- reqweaver:section:start id="TA-04.4.8" -->
#### 4.4.8. Защита информации

<!-- reqweaver:section:end id="TA-04.4.8" -->

<!-- reqweaver:section:start id="TA-04.4.9" -->
#### 4.4.9. Сохранность информации

<!-- reqweaver:section:end id="TA-04.4.9" -->

<!-- reqweaver:section:start id="TA-04.4.10" -->
#### 4.4.10. Защита от внешних воздействий

<!-- reqweaver:section:end id="TA-04.4.10" -->

<!-- reqweaver:section:start id="TA-04.4.11" -->
#### 4.4.11. Патентная чистота и патентоспособность

<!-- reqweaver:section:end id="TA-04.4.11" -->

<!-- reqweaver:section:start id="TA-04.4.12" -->
#### 4.4.12. Стандартизация и унификация

<!-- reqweaver:section:end id="TA-04.4.12" -->

<!-- reqweaver:section:start id="TA-04.4.13" -->
#### 4.4.13. Дополнительные требования

<!-- reqweaver:section:end id="TA-04.4.13" -->

<!-- reqweaver:section:start id="TA-04.5" -->
### 4.5. Состав и параметры технических средств

<!-- reqweaver:section:end id="TA-04.5" -->

<!-- reqweaver:section:start id="TA-04.6" -->
### 4.6. Информационная и программная совместимость

<!-- reqweaver:section:end id="TA-04.6" -->

<!-- reqweaver:section:start id="TA-04.7" -->
### 4.7. Маркировка и упаковка

<!-- reqweaver:section:end id="TA-04.7" -->

<!-- reqweaver:section:start id="TA-04.8" -->
### 4.8. Транспортирование и хранение

<!-- reqweaver:section:end id="TA-04.8" -->

<!-- reqweaver:section:start id="TA-05" -->
## 5. Состав и содержание работ по созданию

<!-- reqweaver:section:end id="TA-05" -->

<!-- reqweaver:section:start id="TA-06" -->
## 6. Порядок разработки и управления изменениями

<!-- reqweaver:section:end id="TA-06" -->

<!-- reqweaver:section:start id="TA-07" -->
## 7. Порядок контроля и приёмки

<!-- reqweaver:section:end id="TA-07" -->

<!-- reqweaver:section:start id="TA-08" -->
## 8. Подготовка объекта автоматизации к вводу в действие

<!-- reqweaver:section:end id="TA-08" -->

<!-- reqweaver:section:start id="TA-09" -->
## 9. Требования к документированию

<!-- reqweaver:section:end id="TA-09" -->

<!-- reqweaver:section:start id="TA-10" -->
## 10. Технико-экономические показатели

<!-- reqweaver:section:end id="TA-10" -->

<!-- reqweaver:section:start id="TA-11" -->
## 11. Источники и основания разработки

<!-- reqweaver:section:end id="TA-11" -->

<!-- reqweaver:section:start id="TA-11.1" -->
### 11.1. Основания для разработки

<!-- reqweaver:section:end id="TA-11.1" -->

<!-- reqweaver:section:start id="TA-11.2" -->
### 11.2. Источники разработки

<!-- reqweaver:section:end id="TA-11.2" -->

<!-- reqweaver:section:start id="TA-12" -->
## 12. Приложения

<!-- reqweaver:section:end id="TA-12" -->

<!-- reqweaver:sections:end -->
