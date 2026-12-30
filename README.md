# YC Storage FinOps

Go library for monitoring and analyzing the costs of [Yandex Cloud Object Storage](https://yandex.cloud/en/services/storage), Cloud Postbox, Data Streams, and Managed Service for YDB using official cloud APIs.

## Planned features

### Object Storage

- Per-bucket storage statistics, object counts, and storage class distribution.
- Historical billable storage usage, API operations, and network traffic, where available.

### Cloud Postbox

- Email consumption and remaining free-tier allowance.
- Actual email delivery service expenses and monthly cost forecasts.

### Data Streams

- Per-stream configuration, billable usage, and expenses, where available.
- Free-tier consumption and monthly cost forecasts.

### Managed Service for YDB

- Per-database configuration and billable usage for Serverless and Dedicated modes.
- Request Unit (RU) consumption, storage usage, and billable network traffic, where available.
- Free-tier consumption, actual billing expenses, and monthly cost forecasts.

### Shared financial monitoring

- Current pricing from official APIs, without hardcoded prices.
- Actual billing costs, discounts, and net charges, with breakdowns by billing account, cloud, folder, service, resource, and SKU, where available.
- Historical consumption and expenditure for caller-specified periods within the history available through official APIs.
- API request counts where supported by the approved data sources.
- Used and remaining free-tier allowances according to the applicable billing periods and limits.
- Estimated end-of-month expenses based on actual month-to-date consumption.
- Cost estimation for caller-defined consumption scenarios, independent of existing resources.
- Decimal monetary precision without premature display rounding; original currency codes and consumption units are preserved, without automatic currency conversion.
- Cost estimates use the tariff applicable to the consumption period and official billing unit conversions.
- Actual billing charges are returned as reported by Billing API, without independent adjustments.
- Deterministic financial calculations can run without network requests when all required inputs are supplied by the caller.

## Scope and constraints

- Go package for integration into calling applications.
- Credentials or credential providers are supplied by the caller, which is responsible for obtaining and refreshing tokens.
- No administrative privileges are required; the package does not assign or modify access roles.
- Configuration is passed explicitly through the Go API, without automatically reading environment variables, configuration files, or YC CLI profiles.
- Independent client instances support different credentials and billing accounts without package-level global state or shared configuration.
- Network methods accept context.Context for caller-controlled cancellation and deadlines.
- API request rate limits are respected for requests using the same limiter, including retries; callers can supply a shared rate limiter to multiple client instances. Coordination of requests by other processes or applications using the same IP address remains the caller's responsibility.
- Automatic retries for temporary failures are bounded, configurable, and can be disabled.
- A single client supports safe concurrent calls from multiple goroutines.
- No internal caching of tariffs, statistics, or API responses; cache management remains with the caller.
- No autonomous logging to stdout, stderr, or files; the caller handles logging.
- Read-only access through Billing API and the official resource management APIs of the four supported services.
- No Monium (Yandex Monitoring) or additional monitoring services.
- No object content downloads, stream message reads, or YQL queries against user databases.
- No internal database, accumulated usage history, or background collection; persistence is the caller's responsibility.
- Actual billing data is distinguished from estimates. Missing values are not treated as zero, and failed API requests return standard Go errors.
- No specialized storage class comparisons, lifecycle or rotation cost modeling, Data Streams mode comparisons, YDB mode comparisons, or separate calculator for the library's own API costs.

## Delivery and acceptance

- Initiative development without an external customer, contract, or contractual deadlines.
- Delivery as a source Go module with versioned releases, public API documentation, integration instructions, and test results.
- No separate executables, installers, or server components.
- Acceptance based on unit and integration tests, concurrent-access checks, and verification of financial results against approved official APIs.

## Additional requirements

- Financial calculations return errors when required inputs are missing rather than producing misleading numerical results.
- Secret credentials must not be disclosed in returned errors or transmitted to unintended services.
- Standard Go runtime environment; no special hardware, independently deployed infrastructure, or additional system components. Go versions, platforms, and software dependencies are selected during technical design.
- Digital distribution through this GitHub repository and versioned releases; no special physical media or warehousing requirements.
- Acceptance requires all agreed requirements to be fulfilled and all required tests to pass, including financial calculation correctness and absence of data races.
- Development stages: approved technical specification, technical design, implementation, testing, release. No mandatory calendar schedule.

**Status:** Early development.
