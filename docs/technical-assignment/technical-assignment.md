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

См. п. 11.1.1. <!-- reqweaver:reference REQ-062 -->

<!-- reqweaver:section:end id="TA-01" -->

<!-- reqweaver:section:start id="TA-02" -->
## 2. Цели и назначение

<!-- reqweaver:section:end id="TA-02" -->

<!-- reqweaver:section:start id="TA-02.1" -->
### 2.1. Цели создания и показатели достижения целей

**2.1.1.** Библиотека должна обеспечивать анализ расходов на Yandex Cloud Object Storage для понимания затрат на его использование. [REQ-001](provenance.md#req-001)

См. п. 2.2.1. <!-- reqweaver:reference REQ-003 -->

См. п. 2.2.2. <!-- reqweaver:reference REQ-004 -->

См. п. 2.2.3. <!-- reqweaver:reference REQ-005 -->

См. п. 4.2.2. <!-- reqweaver:reference REQ-008 -->

См. п. 4.2.8. <!-- reqweaver:reference REQ-016 -->

См. п. 4.2.15. <!-- reqweaver:reference REQ-023 -->

См. п. 4.2.16. <!-- reqweaver:reference REQ-024 -->

См. п. 7.4. <!-- reqweaver:reference REQ-072 -->

См. п. 7.5. <!-- reqweaver:reference REQ-082 -->

<!-- reqweaver:section:end id="TA-02.1" -->

<!-- reqweaver:section:start id="TA-02.2" -->
### 2.2. Назначение и область применения

**2.2.1.** Библиотека должна обеспечивать анализ расходов на Yandex Cloud Cloud Postbox для понимания затрат на его использование. [REQ-003](provenance.md#req-003)

**2.2.2.** Библиотека должна обеспечивать анализ расходов на Yandex Cloud Data Streams для понимания затрат на его использование. [REQ-004](provenance.md#req-004)

**2.2.3.** Библиотека должна обеспечивать анализ расходов на Managed Service for YDB в Yandex Cloud для понимания затрат на его использование. [REQ-005](provenance.md#req-005)

**2.2.4.** В текущей области применения библиотека должна ограничивать мониторинг сервисами Object Storage, Cloud Postbox, Data Streams и Managed Service for YDB. [REQ-006](provenance.md#req-006)

См. п. 2.1.1. <!-- reqweaver:reference REQ-001 -->

См. п. 4.3.4.1. <!-- reqweaver:reference REQ-011 -->

См. п. 4.2.7. <!-- reqweaver:reference REQ-015 -->

См. п. 4.2.9. <!-- reqweaver:reference REQ-017 -->

См. п. 4.2.13. <!-- reqweaver:reference REQ-021 -->

См. п. 4.2.17. <!-- reqweaver:reference REQ-025 -->

См. п. 4.2.18. <!-- reqweaver:reference REQ-026 -->

См. п. 4.2.19. <!-- reqweaver:reference REQ-027 -->

См. п. 4.2.20. <!-- reqweaver:reference REQ-028 -->

<!-- reqweaver:section:end id="TA-02.2" -->

<!-- reqweaver:section:start id="TA-03" -->
## 3. Характеристика объекта автоматизации и условия эксплуатации

**3.1.** Библиотека должна работать в стандартной среде исполнения Go; конкретные версии Go и поддерживаемые платформы определяются на этапе технического проектирования. [REQ-076](provenance.md#req-076)

**3.2.** Использование библиотеки не должно требовать развёртывания самостоятельной инфраструктуры для неё. [REQ-078](provenance.md#req-078)

**3.3.** Использование библиотеки не должно требовать дополнительных системных компонентов помимо стандартной среды исполнения Go и согласованных внешних API; выбор программных зависимостей относится к техническому проектированию. [REQ-079](provenance.md#req-079)

См. п. 4.3.4.1. <!-- reqweaver:reference REQ-011 -->

См. п. 4.2.9. <!-- reqweaver:reference REQ-017 -->

См. п. 4.2.13. <!-- reqweaver:reference REQ-021 -->

См. п. 4.2.21. <!-- reqweaver:reference REQ-029 -->

См. п. 4.2.22. <!-- reqweaver:reference REQ-030 -->

См. п. 4.2.24. <!-- reqweaver:reference REQ-032 -->

См. п. 4.2.25. <!-- reqweaver:reference REQ-033 -->

См. п. 4.2.31. <!-- reqweaver:reference REQ-039 -->

См. п. 4.2.33. <!-- reqweaver:reference REQ-041 -->

См. п. 4.2.38. <!-- reqweaver:reference REQ-046 -->

См. п. 4.2.39. <!-- reqweaver:reference REQ-047 -->

См. п. 4.2.53. <!-- reqweaver:reference REQ-061 -->

См. п. 4.5.1. <!-- reqweaver:reference REQ-077 -->

<!-- reqweaver:section:end id="TA-03" -->

<!-- reqweaver:section:start id="TA-04" -->
## 4. Требования к системе и программному изделию

<!-- reqweaver:section:end id="TA-04" -->

<!-- reqweaver:section:start id="TA-04.1" -->
### 4.1. Структура и функционирование системы

Нормативная основа: ГОСТ 34.602-2020, п. 4.6.1. <!-- reqweaver:normative-source -->

**4.1.1.** Библиотека должна работать без изменения состояния облачных ресурсов. [REQ-002](provenance.md#req-002)

См. п. 4.3.4.1. <!-- reqweaver:reference REQ-011 -->

См. п. 4.3.2.1. <!-- reqweaver:reference REQ-012 -->

См. п. 4.2.9. <!-- reqweaver:reference REQ-017 -->

См. п. 4.2.12. <!-- reqweaver:reference REQ-020 -->

См. п. 4.2.13. <!-- reqweaver:reference REQ-021 -->

См. п. 4.2.21. <!-- reqweaver:reference REQ-029 -->

См. п. 4.2.24. <!-- reqweaver:reference REQ-032 -->

См. п. 4.2.25. <!-- reqweaver:reference REQ-033 -->

См. п. 4.2.31. <!-- reqweaver:reference REQ-039 -->

См. п. 4.2.33. <!-- reqweaver:reference REQ-041 -->

См. п. 4.2.35. <!-- reqweaver:reference REQ-043 -->

См. п. 4.2.37. <!-- reqweaver:reference REQ-045 -->

См. п. 4.2.38. <!-- reqweaver:reference REQ-046 -->

См. п. 4.2.39. <!-- reqweaver:reference REQ-047 -->

См. п. 4.2.52. <!-- reqweaver:reference REQ-060 -->

См. п. 4.2.53. <!-- reqweaver:reference REQ-061 -->

<!-- reqweaver:section:end id="TA-04.1" -->

<!-- reqweaver:section:start id="TA-04.2" -->
### 4.2. Функции и задачи

Нормативная основа: ГОСТ 19.201-78, п. 2.4.1. <!-- reqweaver:normative-source -->

Нормативная основа: ГОСТ 34.602-2020, п. 4.6.2. <!-- reqweaver:normative-source -->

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

**4.2.13.** При сборе финансовой статистики библиотека должна использовать Billing API и API управления поддерживаемыми ресурсами, не скачивая содержимое объектов, не читая сообщения из потоков и не выполняя YQL-запросы к пользовательским базам данных. [REQ-021](provenance.md#req-021)

**4.2.14.** Библиотека не должна реализовывать отдельный калькулятор оценочной стоимости собственных запросов к облачным API. [REQ-022](provenance.md#req-022)

**4.2.15.** Библиотека должна по запросу вызывающего кода рассчитывать оценочный прогноз итоговых расходов поддерживаемых сервисов до конца текущего календарного месяца по фактическому потреблению с начала месяца, учитывая бесплатные объёмы, ступенчатые тарифы и действующие скидки при наличии соответствующих данных. [REQ-023](provenance.md#req-023)

**4.2.16.** Библиотека должна рассчитывать оценочную стоимость заданного вызывающим кодом сценария потребления поддерживаемых сервисов по соответствующим тарифам независимо от фактического потребления и наличия моделируемых облачных ресурсов. [REQ-024](provenance.md#req-024)

**4.2.17.** Специализированное сравнение классов Object Storage STANDARD, COLD и ICE, включая расчёт точки безубыточности перехода, не входит в согласованную область функциональности библиотеки. [REQ-025](provenance.md#req-025)

**4.2.18.** Моделирование стоимости политик ротации, переходов между классами и удаления объектов Object Storage не входит в согласованную область функциональности библиотеки. [REQ-026](provenance.md#req-026)

**4.2.19.** Специализированное сравнение стоимости режимов Provisioned и On-demand Data Streams не входит в согласованную область функциональности библиотеки. [REQ-027](provenance.md#req-027)

**4.2.20.** Специализированное сравнение стоимости режимов Serverless и Dedicated Managed Service for YDB не входит в согласованную область функциональности библиотеки. [REQ-028](provenance.md#req-028)

**4.2.21.** Библиотека должна получать готовые учётные данные либо поставщика учётных данных от вызывающего кода, оставляя ответственность за получение и обновление токенов вызывающему коду и не реализуя собственной системы управления учётными данными. [REQ-029](provenance.md#req-029)

**4.2.22.** Для выполнения согласованных функций библиотека не должна требовать административных прав; достаточно прав чтения, необходимых для соответствующих официальных API. [REQ-030](provenance.md#req-030)

**4.2.23.** Библиотека не должна самостоятельно назначать или изменять роли доступа. [REQ-031](provenance.md#req-031)

**4.2.24.** Библиотека должна получать конфигурацию через программный интерфейс от вызывающего кода, не читая самостоятельно конфигурационные файлы, переменные окружения и профили YC CLI. [REQ-032](provenance.md#req-032)

**4.2.25.** Библиотека должна позволять одновременно использовать независимые экземпляры клиента с различными учётными данными и платёжными аккаунтами без глобального состояния и общей конфигурации на уровне пакета. [REQ-033](provenance.md#req-033)

**4.2.26.** Библиотека должна сохранять доступную десятичную точность денежных величин и промежуточных вычислений без преждевременного округления для отображения; округление для отображения выполняет вызывающий код. [REQ-034](provenance.md#req-034)

**4.2.27.** Библиотека должна возвращать денежные значения в исходной валюте вместе с её кодом, не выполняя автоматическую конвертацию валют. [REQ-035](provenance.md#req-035)

**4.2.28.** Библиотека должна сохранять исходные единицы потребления и при расчёте стоимости выполнять необходимые преобразования согласно официальным правилам тарификации, не смешивая несопоставимые единицы измерения. [REQ-036](provenance.md#req-036)

**4.2.29.** При оценочных расчётах библиотека должна применять тарифы, действующие в соответствующем периоде потребления. [REQ-037](provenance.md#req-037)

**4.2.30.** Библиотека должна возвращать фактические начисления согласно данным Billing API на момент запроса без самостоятельной корректировки полученных начислений. [REQ-038](provenance.md#req-038)

**4.2.31.** Функции финансовых расчётов библиотеки должны выполняться без сетевых запросов, если все необходимые тарифы, параметры потребления и скидки предоставлены вызывающим кодом. [REQ-039](provenance.md#req-039)

**4.2.32.** Функции финансовых расчётов библиотеки должны возвращать одинаковый результат при одинаковых входных данных. [REQ-040](provenance.md#req-040)

**4.2.33.** Все публичные методы библиотеки, выполняющие сетевые запросы, должны принимать context.Context и учитывать отмену операций и сроки их выполнения, заданные вызывающим кодом. [REQ-041](provenance.md#req-041)

**4.2.34.** Библиотека должна обеспечивать соблюдение ограничений частоты запросов официальных API посредством управляемого ограничителя без глобального состояния пакета. [REQ-042](provenance.md#req-042)

**4.2.35.** Библиотека должна позволять вызывающему коду передавать общий ограничитель частоты запросов нескольким экземплярам клиента. [REQ-043](provenance.md#req-043)

**4.2.36.** Библиотека должна выполнять ограниченное количество автоматических повторных сетевых запросов при временных ошибках с возможностью настройки и отключения повторов вызывающим кодом. [REQ-044](provenance.md#req-044)

**4.2.37.** Один экземпляр клиента библиотеки должен поддерживать безопасные одновременные вызовы из нескольких goroutine без гонок данных с соблюдением ограничений API. [REQ-045](provenance.md#req-045)

**4.2.38.** Библиотека не должна самостоятельно кешировать тарифы, статистику и ответы API; кеширование и управление актуальностью сохранённых данных остаются ответственностью вызывающего кода. [REQ-046](provenance.md#req-046)

**4.2.39.** Библиотека не должна самостоятельно записывать журналы в stdout, stderr или файлы; результаты и ошибки возвращаются вызывающему коду, который отвечает за логирование. [REQ-047](provenance.md#req-047)

**4.2.40.** Библиотека должна предоставлять объём хранения Object Storage при наличии соответствующих данных в согласованных официальных API. [REQ-048](provenance.md#req-048)

**4.2.41.** Библиотека должна предоставлять количество объектов Object Storage при наличии соответствующих данных в согласованных официальных API. [REQ-049](provenance.md#req-049)

**4.2.42.** Библиотека должна предоставлять распределение объёма хранения Object Storage по классам хранения при наличии соответствующих данных в согласованных официальных API. [REQ-050](provenance.md#req-050)

**4.2.43.** Библиотека должна предоставлять сведения о тарифицируемых операциях Object Storage при наличии соответствующих данных в согласованных официальных API. [REQ-051](provenance.md#req-051)

**4.2.44.** Библиотека должна предоставлять сведения о сетевом трафике Object Storage при наличии соответствующих данных в согласованных официальных API. [REQ-052](provenance.md#req-052)

**4.2.45.** Библиотека должна предоставлять количество писем Cloud Postbox при наличии соответствующих данных в согласованных официальных API. [REQ-053](provenance.md#req-053)

**4.2.46.** Библиотека должна предоставлять конфигурацию потоков Data Streams при наличии соответствующих данных в согласованных официальных API. [REQ-054](provenance.md#req-054)

**4.2.47.** Библиотека должна предоставлять сведения о тарифицируемом потреблении Data Streams при наличии соответствующих данных в согласованных официальных API. [REQ-055](provenance.md#req-055)

**4.2.48.** Библиотека должна предоставлять конфигурацию баз Managed Service for YDB при наличии соответствующих данных в согласованных официальных API. [REQ-056](provenance.md#req-056)

**4.2.49.** Библиотека должна предоставлять потребление Request Units (RU) Managed Service for YDB при наличии соответствующих данных в согласованных официальных API. [REQ-057](provenance.md#req-057)

**4.2.50.** Библиотека должна предоставлять объём хранения Managed Service for YDB при наличии соответствующих данных в согласованных официальных API. [REQ-058](provenance.md#req-058)

**4.2.51.** Библиотека должна предоставлять сведения о тарифицируемом сетевом трафике Managed Service for YDB при наличии соответствующих данных в согласованных официальных API. [REQ-059](provenance.md#req-059)

**4.2.52.** Гарантия соблюдения ограничений частоты запросов распространяется на запросы библиотеки, проходящие через один и тот же управляемый ограничитель, включая повторные запросы. [REQ-060](provenance.md#req-060)

**4.2.53.** Координация запросов сторонних приложений и процессов, использующих тот же IP-адрес и не проходящих через общий ограничитель библиотеки, остаётся ответственностью вызывающего кода. [REQ-061](provenance.md#req-061)

См. п. 4.3.1.1. <!-- reqweaver:reference REQ-073 -->

<!-- reqweaver:section:end id="TA-04.2" -->

<!-- reqweaver:section:start id="TA-04.3" -->
### 4.3. Виды обеспечения

Нормативная основа: ГОСТ 34.602-2020, п. 4.6.3. <!-- reqweaver:normative-source -->

<!-- reqweaver:section:end id="TA-04.3" -->

<!-- reqweaver:section:start id="TA-04.3.1" -->
#### 4.3.1. Математическое обеспечение

Нормативная основа: ГОСТ 34.602-2020, п. 4.6.3.1. <!-- reqweaver:normative-source -->

**4.3.1.1.** При отсутствии обязательных данных для финансового расчёта библиотека должна возвращать ошибку вместо недостоверного числового результата. [REQ-073](provenance.md#req-073)

См. п. 4.2.6. <!-- reqweaver:reference REQ-014 -->

См. п. 4.2.8. <!-- reqweaver:reference REQ-016 -->

См. п. 4.2.15. <!-- reqweaver:reference REQ-023 -->

См. п. 4.2.16. <!-- reqweaver:reference REQ-024 -->

См. п. 4.2.26. <!-- reqweaver:reference REQ-034 -->

См. п. 4.2.27. <!-- reqweaver:reference REQ-035 -->

См. п. 4.2.28. <!-- reqweaver:reference REQ-036 -->

См. п. 4.2.29. <!-- reqweaver:reference REQ-037 -->

См. п. 4.2.31. <!-- reqweaver:reference REQ-039 -->

См. п. 4.2.32. <!-- reqweaver:reference REQ-040 -->

<!-- reqweaver:section:end id="TA-04.3.1" -->

<!-- reqweaver:section:start id="TA-04.3.2" -->
#### 4.3.2. Информационное обеспечение

Нормативная основа: ГОСТ 34.602-2020, п. 4.6.3.2. <!-- reqweaver:normative-source -->

**4.3.2.1.** Библиотека не должна использовать базы данных или самостоятельно хранить накопленную историю расходов и потребления; при необходимости хранение выполняет вызывающий код. [REQ-012](provenance.md#req-012)

См. п. 4.2.1. <!-- reqweaver:reference REQ-007 -->

См. п. 4.2.2. <!-- reqweaver:reference REQ-008 -->

См. п. 4.2.3. <!-- reqweaver:reference REQ-009 -->

См. п. 4.2.4. <!-- reqweaver:reference REQ-010 -->

См. п. 4.2.5. <!-- reqweaver:reference REQ-013 -->

См. п. 4.2.6. <!-- reqweaver:reference REQ-014 -->

См. п. 4.2.8. <!-- reqweaver:reference REQ-016 -->

См. п. 4.2.10. <!-- reqweaver:reference REQ-018 -->

См. п. 4.2.11. <!-- reqweaver:reference REQ-019 -->

См. п. 4.2.24. <!-- reqweaver:reference REQ-032 -->

См. п. 4.2.26. <!-- reqweaver:reference REQ-034 -->

См. п. 4.2.27. <!-- reqweaver:reference REQ-035 -->

См. п. 4.2.28. <!-- reqweaver:reference REQ-036 -->

См. п. 4.2.29. <!-- reqweaver:reference REQ-037 -->

См. п. 4.2.30. <!-- reqweaver:reference REQ-038 -->

См. п. 4.2.38. <!-- reqweaver:reference REQ-046 -->

См. п. 4.2.40. <!-- reqweaver:reference REQ-048 -->

См. п. 4.2.41. <!-- reqweaver:reference REQ-049 -->

См. п. 4.2.42. <!-- reqweaver:reference REQ-050 -->

См. п. 4.2.43. <!-- reqweaver:reference REQ-051 -->

См. п. 4.2.44. <!-- reqweaver:reference REQ-052 -->

См. п. 4.2.45. <!-- reqweaver:reference REQ-053 -->

См. п. 4.2.46. <!-- reqweaver:reference REQ-054 -->

См. п. 4.2.47. <!-- reqweaver:reference REQ-055 -->

См. п. 4.2.48. <!-- reqweaver:reference REQ-056 -->

См. п. 4.2.49. <!-- reqweaver:reference REQ-057 -->

См. п. 4.2.50. <!-- reqweaver:reference REQ-058 -->

См. п. 4.2.51. <!-- reqweaver:reference REQ-059 -->

<!-- reqweaver:section:end id="TA-04.3.2" -->

<!-- reqweaver:section:start id="TA-04.3.3" -->
#### 4.3.3. Лингвистическое обеспечение

Нормативная основа: ГОСТ 34.602-2020, п. 4.6.3.3. <!-- reqweaver:normative-source -->

См. п. 4.3.4.1. <!-- reqweaver:reference REQ-011 -->

<!-- reqweaver:section:end id="TA-04.3.3" -->

<!-- reqweaver:section:start id="TA-04.3.4" -->
#### 4.3.4. Программное обеспечение

Нормативная основа: ГОСТ 34.602-2020, п. 4.6.3.4. <!-- reqweaver:normative-source -->

**4.3.4.1.** Программное изделие должно представлять собой пакет языка Go, предназначенный для использования вызывающим кодом. [REQ-011](provenance.md#req-011)

См. п. 4.1.1. <!-- reqweaver:reference REQ-002 -->

См. п. 4.3.2.1. <!-- reqweaver:reference REQ-012 -->

См. п. 4.2.9. <!-- reqweaver:reference REQ-017 -->

См. п. 4.2.13. <!-- reqweaver:reference REQ-021 -->

См. п. 4.2.21. <!-- reqweaver:reference REQ-029 -->

См. п. 4.2.24. <!-- reqweaver:reference REQ-032 -->

См. п. 4.2.25. <!-- reqweaver:reference REQ-033 -->

См. п. 4.2.31. <!-- reqweaver:reference REQ-039 -->

См. п. 4.2.33. <!-- reqweaver:reference REQ-041 -->

См. п. 4.2.34. <!-- reqweaver:reference REQ-042 -->

См. п. 4.2.35. <!-- reqweaver:reference REQ-043 -->

См. п. 4.2.36. <!-- reqweaver:reference REQ-044 -->

См. п. 4.2.37. <!-- reqweaver:reference REQ-045 -->

См. п. 4.2.38. <!-- reqweaver:reference REQ-046 -->

См. п. 4.2.39. <!-- reqweaver:reference REQ-047 -->

См. п. 4.7.3. <!-- reqweaver:reference REQ-068 -->

См. п. 3.3. <!-- reqweaver:reference REQ-079 -->

<!-- reqweaver:section:end id="TA-04.3.4" -->

<!-- reqweaver:section:start id="TA-04.3.5" -->
#### 4.3.5. Техническое обеспечение

<!-- reqweaver:section:end id="TA-04.3.5" -->

<!-- reqweaver:section:start id="TA-04.3.6" -->
#### 4.3.6. Метрологическое обеспечение

<!-- reqweaver:section:end id="TA-04.3.6" -->

<!-- reqweaver:section:start id="TA-04.3.7" -->
#### 4.3.7. Организационное обеспечение

Нормативная основа: ГОСТ 34.602-2020, п. 4.6.3.7. <!-- reqweaver:normative-source -->

См. п. 4.3.2.1. <!-- reqweaver:reference REQ-012 -->

См. п. 4.2.12. <!-- reqweaver:reference REQ-020 -->

См. п. 4.2.21. <!-- reqweaver:reference REQ-029 -->

См. п. 4.2.22. <!-- reqweaver:reference REQ-030 -->

См. п. 4.2.23. <!-- reqweaver:reference REQ-031 -->

См. п. 4.2.24. <!-- reqweaver:reference REQ-032 -->

См. п. 4.2.33. <!-- reqweaver:reference REQ-041 -->

См. п. 4.2.36. <!-- reqweaver:reference REQ-044 -->

См. п. 4.2.38. <!-- reqweaver:reference REQ-046 -->

См. п. 4.2.39. <!-- reqweaver:reference REQ-047 -->

См. п. 4.2.52. <!-- reqweaver:reference REQ-060 -->

См. п. 4.2.53. <!-- reqweaver:reference REQ-061 -->

<!-- reqweaver:section:end id="TA-04.3.7" -->

<!-- reqweaver:section:start id="TA-04.3.8" -->
#### 4.3.8. Методическое обеспечение

Нормативная основа: ГОСТ 34.602-2020, п. 4.6.3.8. <!-- reqweaver:normative-source -->

<!-- reqweaver:section:end id="TA-04.3.8" -->

<!-- reqweaver:section:start id="TA-04.4" -->
### 4.4. Общие технические требования

Нормативная основа: ГОСТ 34.602-2020, п. 4.6.4. <!-- reqweaver:normative-source -->

<!-- reqweaver:section:end id="TA-04.4" -->

<!-- reqweaver:section:start id="TA-04.4.1" -->
#### 4.4.1. Персонал и пользователи

<!-- reqweaver:section:end id="TA-04.4.1" -->

<!-- reqweaver:section:start id="TA-04.4.2" -->
#### 4.4.2. Показатели назначения

Нормативная основа: ГОСТ 34.602-2020, п. 4.6.4.2. <!-- reqweaver:normative-source -->

См. п. 4.2.1. <!-- reqweaver:reference REQ-007 -->

См. п. 4.2.2. <!-- reqweaver:reference REQ-008 -->

См. п. 4.2.3. <!-- reqweaver:reference REQ-009 -->

См. п. 4.2.4. <!-- reqweaver:reference REQ-010 -->

См. п. 4.2.5. <!-- reqweaver:reference REQ-013 -->

См. п. 4.2.8. <!-- reqweaver:reference REQ-016 -->

См. п. 4.2.15. <!-- reqweaver:reference REQ-023 -->

См. п. 4.2.16. <!-- reqweaver:reference REQ-024 -->

См. п. 4.2.26. <!-- reqweaver:reference REQ-034 -->

См. п. 4.2.27. <!-- reqweaver:reference REQ-035 -->

См. п. 4.2.28. <!-- reqweaver:reference REQ-036 -->

См. п. 4.2.30. <!-- reqweaver:reference REQ-038 -->

См. п. 4.2.40. <!-- reqweaver:reference REQ-048 -->

См. п. 4.2.41. <!-- reqweaver:reference REQ-049 -->

См. п. 4.2.42. <!-- reqweaver:reference REQ-050 -->

См. п. 4.2.43. <!-- reqweaver:reference REQ-051 -->

См. п. 4.2.44. <!-- reqweaver:reference REQ-052 -->

См. п. 4.2.45. <!-- reqweaver:reference REQ-053 -->

См. п. 4.2.46. <!-- reqweaver:reference REQ-054 -->

См. п. 4.2.47. <!-- reqweaver:reference REQ-055 -->

См. п. 4.2.48. <!-- reqweaver:reference REQ-056 -->

См. п. 4.2.49. <!-- reqweaver:reference REQ-057 -->

См. п. 4.2.50. <!-- reqweaver:reference REQ-058 -->

См. п. 4.2.51. <!-- reqweaver:reference REQ-059 -->

См. п. 7.4. <!-- reqweaver:reference REQ-072 -->

<!-- reqweaver:section:end id="TA-04.4.2" -->

<!-- reqweaver:section:start id="TA-04.4.3" -->
#### 4.4.3. Надёжность

Нормативная основа: ГОСТ 19.201-78, п. 2.4.2. <!-- reqweaver:normative-source -->

Нормативная основа: ГОСТ 34.602-2020, п. 4.6.4.3. <!-- reqweaver:normative-source -->

См. п. 4.2.10. <!-- reqweaver:reference REQ-018 -->

См. п. 4.2.11. <!-- reqweaver:reference REQ-019 -->

См. п. 4.2.12. <!-- reqweaver:reference REQ-020 -->

См. п. 4.2.25. <!-- reqweaver:reference REQ-033 -->

См. п. 4.2.26. <!-- reqweaver:reference REQ-034 -->

См. п. 4.2.28. <!-- reqweaver:reference REQ-036 -->

См. п. 4.2.30. <!-- reqweaver:reference REQ-038 -->

См. п. 4.2.32. <!-- reqweaver:reference REQ-040 -->

См. п. 4.2.33. <!-- reqweaver:reference REQ-041 -->

См. п. 4.2.34. <!-- reqweaver:reference REQ-042 -->

См. п. 4.2.35. <!-- reqweaver:reference REQ-043 -->

См. п. 4.2.36. <!-- reqweaver:reference REQ-044 -->

См. п. 4.2.37. <!-- reqweaver:reference REQ-045 -->

См. п. 4.2.38. <!-- reqweaver:reference REQ-046 -->

См. п. 4.2.52. <!-- reqweaver:reference REQ-060 -->

См. п. 4.2.53. <!-- reqweaver:reference REQ-061 -->

См. п. 7.1. <!-- reqweaver:reference REQ-069 -->

См. п. 7.2. <!-- reqweaver:reference REQ-070 -->

См. п. 7.3. <!-- reqweaver:reference REQ-071 -->

См. п. 4.3.1.1. <!-- reqweaver:reference REQ-073 -->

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

**4.4.8.1.** Библиотека не должна раскрывать секретные учётные данные в возвращаемых ошибках. [REQ-074](provenance.md#req-074)

**4.4.8.2.** Библиотека не должна передавать секретные учётные данные сервисам, для которых эти данные не предназначены. [REQ-075](provenance.md#req-075)

См. п. 4.1.1. <!-- reqweaver:reference REQ-002 -->

См. п. 4.2.9. <!-- reqweaver:reference REQ-017 -->

См. п. 4.2.13. <!-- reqweaver:reference REQ-021 -->

См. п. 4.2.21. <!-- reqweaver:reference REQ-029 -->

См. п. 4.2.22. <!-- reqweaver:reference REQ-030 -->

См. п. 4.2.23. <!-- reqweaver:reference REQ-031 -->

См. п. 4.2.25. <!-- reqweaver:reference REQ-033 -->

См. п. 4.2.39. <!-- reqweaver:reference REQ-047 -->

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

Нормативная основа: ГОСТ 34.602-2020, п. 4.6.4.12. <!-- reqweaver:normative-source -->

См. п. 4.3.4.1. <!-- reqweaver:reference REQ-011 -->

См. п. 4.2.6. <!-- reqweaver:reference REQ-014 -->

См. п. 4.2.9. <!-- reqweaver:reference REQ-017 -->

См. п. 4.2.12. <!-- reqweaver:reference REQ-020 -->

См. п. 4.2.13. <!-- reqweaver:reference REQ-021 -->

См. п. 4.2.27. <!-- reqweaver:reference REQ-035 -->

См. п. 4.2.28. <!-- reqweaver:reference REQ-036 -->

См. п. 4.2.33. <!-- reqweaver:reference REQ-041 -->

<!-- reqweaver:section:end id="TA-04.4.12" -->

<!-- reqweaver:section:start id="TA-04.4.13" -->
#### 4.4.13. Дополнительные требования

<!-- reqweaver:section:end id="TA-04.4.13" -->

<!-- reqweaver:section:start id="TA-04.5" -->
### 4.5. Состав и параметры технических средств

Нормативная основа: ГОСТ 19.201-78, п. 2.4.4. <!-- reqweaver:normative-source -->

**4.5.1.** Для использования библиотеки не должно требоваться специальное оборудование. [REQ-077](provenance.md#req-077)

См. п. 3.1. <!-- reqweaver:reference REQ-076 -->

<!-- reqweaver:section:end id="TA-04.5" -->

<!-- reqweaver:section:start id="TA-04.6" -->
### 4.6. Информационная и программная совместимость

Нормативная основа: ГОСТ 19.201-78, п. 2.4.5. <!-- reqweaver:normative-source -->

См. п. 4.2.1. <!-- reqweaver:reference REQ-007 -->

См. п. 4.2.2. <!-- reqweaver:reference REQ-008 -->

См. п. 4.2.3. <!-- reqweaver:reference REQ-009 -->

См. п. 4.2.4. <!-- reqweaver:reference REQ-010 -->

См. п. 4.3.4.1. <!-- reqweaver:reference REQ-011 -->

См. п. 4.3.2.1. <!-- reqweaver:reference REQ-012 -->

См. п. 4.2.5. <!-- reqweaver:reference REQ-013 -->

См. п. 4.2.6. <!-- reqweaver:reference REQ-014 -->

См. п. 4.2.8. <!-- reqweaver:reference REQ-016 -->

См. п. 4.2.9. <!-- reqweaver:reference REQ-017 -->

См. п. 4.2.11. <!-- reqweaver:reference REQ-019 -->

См. п. 4.2.12. <!-- reqweaver:reference REQ-020 -->

См. п. 4.2.13. <!-- reqweaver:reference REQ-021 -->

См. п. 4.2.15. <!-- reqweaver:reference REQ-023 -->

См. п. 4.2.16. <!-- reqweaver:reference REQ-024 -->

См. п. 4.2.21. <!-- reqweaver:reference REQ-029 -->

См. п. 4.2.22. <!-- reqweaver:reference REQ-030 -->

См. п. 4.2.23. <!-- reqweaver:reference REQ-031 -->

См. п. 4.2.24. <!-- reqweaver:reference REQ-032 -->

См. п. 4.2.25. <!-- reqweaver:reference REQ-033 -->

См. п. 4.2.26. <!-- reqweaver:reference REQ-034 -->

См. п. 4.2.27. <!-- reqweaver:reference REQ-035 -->

См. п. 4.2.28. <!-- reqweaver:reference REQ-036 -->

См. п. 4.2.29. <!-- reqweaver:reference REQ-037 -->

См. п. 4.2.30. <!-- reqweaver:reference REQ-038 -->

См. п. 4.2.31. <!-- reqweaver:reference REQ-039 -->

См. п. 4.2.32. <!-- reqweaver:reference REQ-040 -->

См. п. 4.2.33. <!-- reqweaver:reference REQ-041 -->

См. п. 4.2.35. <!-- reqweaver:reference REQ-043 -->

См. п. 4.2.37. <!-- reqweaver:reference REQ-045 -->

См. п. 4.2.38. <!-- reqweaver:reference REQ-046 -->

См. п. 4.2.39. <!-- reqweaver:reference REQ-047 -->

См. п. 4.2.40. <!-- reqweaver:reference REQ-048 -->

См. п. 4.2.41. <!-- reqweaver:reference REQ-049 -->

См. п. 4.2.42. <!-- reqweaver:reference REQ-050 -->

См. п. 4.2.43. <!-- reqweaver:reference REQ-051 -->

См. п. 4.2.44. <!-- reqweaver:reference REQ-052 -->

См. п. 4.2.45. <!-- reqweaver:reference REQ-053 -->

См. п. 4.2.46. <!-- reqweaver:reference REQ-054 -->

См. п. 4.2.47. <!-- reqweaver:reference REQ-055 -->

См. п. 4.2.48. <!-- reqweaver:reference REQ-056 -->

См. п. 4.2.49. <!-- reqweaver:reference REQ-057 -->

См. п. 4.2.50. <!-- reqweaver:reference REQ-058 -->

См. п. 4.2.51. <!-- reqweaver:reference REQ-059 -->

См. п. 4.2.52. <!-- reqweaver:reference REQ-060 -->

См. п. 4.2.53. <!-- reqweaver:reference REQ-061 -->

См. п. 4.7.1. <!-- reqweaver:reference REQ-063 -->

См. п. 4.3.1.1. <!-- reqweaver:reference REQ-073 -->

См. п. 4.4.8.1. <!-- reqweaver:reference REQ-074 -->

См. п. 4.4.8.2. <!-- reqweaver:reference REQ-075 -->

См. п. 3.1. <!-- reqweaver:reference REQ-076 -->

<!-- reqweaver:section:end id="TA-04.6" -->

<!-- reqweaver:section:start id="TA-04.7" -->
### 4.7. Маркировка и упаковка

Нормативная основа: ГОСТ 19.201-78, п. 2.4.6. <!-- reqweaver:normative-source -->

**4.7.1.** Программное изделие должно поставляться в виде исходного Go-модуля. [REQ-063](provenance.md#req-063)

**4.7.2.** Релизы программного изделия должны иметь версии. [REQ-064](provenance.md#req-064)

**4.7.3.** Отдельные исполняемые файлы, установщики и серверные компоненты не входят в комплект поставки библиотеки. [REQ-068](provenance.md#req-068)

См. п. 4.8.1. <!-- reqweaver:reference REQ-080 -->

См. п. 4.8.2. <!-- reqweaver:reference REQ-081 -->

<!-- reqweaver:section:end id="TA-04.7" -->

<!-- reqweaver:section:start id="TA-04.8" -->
### 4.8. Транспортирование и хранение

Нормативная основа: ГОСТ 19.201-78, п. 2.4.7. <!-- reqweaver:normative-source -->

**4.8.1.** Библиотека должна распространяться в цифровом виде через существующий репозиторий github.com/bogachenko/yc-storage-finops и его версионированные релизы. [REQ-080](provenance.md#req-080)

**4.8.2.** К поставке библиотеки не предъявляются специальные требования к физическим носителям и складированию. [REQ-081](provenance.md#req-081)

См. п. 4.7.1. <!-- reqweaver:reference REQ-063 -->

См. п. 4.7.2. <!-- reqweaver:reference REQ-064 -->

<!-- reqweaver:section:end id="TA-04.8" -->

<!-- reqweaver:section:start id="TA-05" -->
## 5. Состав и содержание работ по созданию

**5.1.** Разработка должна выполняться в последовательности: формирование и утверждение технического задания, техническое проектирование, реализация, испытания, выпуск. [REQ-083](provenance.md#req-083)

**5.2.** Обязательный календарный график разработки не устанавливается. [REQ-084](provenance.md#req-084)

<!-- reqweaver:section:end id="TA-05" -->

<!-- reqweaver:section:start id="TA-06" -->
## 6. Порядок разработки и управления изменениями

См. п. 5.1. <!-- reqweaver:reference REQ-083 -->

См. п. 5.2. <!-- reqweaver:reference REQ-084 -->

<!-- reqweaver:section:end id="TA-06" -->

<!-- reqweaver:section:start id="TA-07" -->
## 7. Порядок контроля и приёмки

**7.1.** При подтверждении выполнения требований к библиотеке должны проводиться модульные тесты. [REQ-069](provenance.md#req-069)

**7.2.** При подтверждении выполнения требований к библиотеке должны проводиться интеграционные тесты. [REQ-070](provenance.md#req-070)

**7.3.** При подтверждении выполнения требований к библиотеке должны проводиться проверки безопасного конкурентного доступа. [REQ-071](provenance.md#req-071)

**7.4.** При подтверждении выполнения требований к библиотеке должна проводиться сверка финансовых результатов с данными согласованных официальных API. [REQ-072](provenance.md#req-072)

**7.5.** Программное изделие подлежит приёмке при выполнении всех согласованных требований и успешном прохождении предусмотренных испытаний, включая подтверждение отсутствия гонок данных и корректности финансовых вычислений. [REQ-082](provenance.md#req-082)

См. п. 9.3. <!-- reqweaver:reference REQ-067 -->

<!-- reqweaver:section:end id="TA-07" -->

<!-- reqweaver:section:start id="TA-08" -->
## 8. Подготовка объекта автоматизации к вводу в действие

См. п. 4.3.4.1. <!-- reqweaver:reference REQ-011 -->

См. п. 4.2.9. <!-- reqweaver:reference REQ-017 -->

См. п. 4.2.13. <!-- reqweaver:reference REQ-021 -->

См. п. 4.2.21. <!-- reqweaver:reference REQ-029 -->

См. п. 4.2.22. <!-- reqweaver:reference REQ-030 -->

См. п. 4.2.24. <!-- reqweaver:reference REQ-032 -->

См. п. 4.2.35. <!-- reqweaver:reference REQ-043 -->

См. п. 4.2.52. <!-- reqweaver:reference REQ-060 -->

См. п. 4.2.53. <!-- reqweaver:reference REQ-061 -->

См. п. 9.1. <!-- reqweaver:reference REQ-065 -->

См. п. 9.2. <!-- reqweaver:reference REQ-066 -->

См. п. 3.2. <!-- reqweaver:reference REQ-078 -->

<!-- reqweaver:section:end id="TA-08" -->

<!-- reqweaver:section:start id="TA-09" -->
## 9. Требования к документированию

**9.1.** Комплект поставки должен содержать документацию публичного API библиотеки. [REQ-065](provenance.md#req-065)

**9.2.** Комплект поставки должен содержать инструкцию по интеграции библиотеки в вызывающий код. [REQ-066](provenance.md#req-066)

**9.3.** Комплект поставки должен содержать результаты испытаний программного изделия. [REQ-067](provenance.md#req-067)

<!-- reqweaver:section:end id="TA-09" -->

<!-- reqweaver:section:start id="TA-10" -->
## 10. Технико-экономические показатели

См. п. 2.1.1. <!-- reqweaver:reference REQ-001 -->

См. п. 2.2.1. <!-- reqweaver:reference REQ-003 -->

См. п. 2.2.2. <!-- reqweaver:reference REQ-004 -->

См. п. 2.2.3. <!-- reqweaver:reference REQ-005 -->

<!-- reqweaver:section:end id="TA-10" -->

<!-- reqweaver:section:start id="TA-11" -->
## 11. Источники и основания разработки

<!-- reqweaver:section:end id="TA-11" -->

<!-- reqweaver:section:start id="TA-11.1" -->
### 11.1. Основания для разработки

**11.1.1.** Разработка YC Storage FinOps ведётся в инициативном порядке без внешнего заказчика, договора и установленных договорных сроков. [REQ-062](provenance.md#req-062)

<!-- reqweaver:section:end id="TA-11.1" -->

<!-- reqweaver:section:start id="TA-11.2" -->
### 11.2. Источники разработки

<!-- reqweaver:section:end id="TA-11.2" -->

<!-- reqweaver:section:start id="TA-12" -->
## 12. Приложения

<!-- reqweaver:section:end id="TA-12" -->

<!-- reqweaver:sections:end -->
