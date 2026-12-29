# YC Storage FinOps

Go library for monitoring, analyzing, and optimizing [Yandex Cloud Object Storage](https://yandex.cloud/en/services/storage) costs, with additional financial monitoring for Cloud Postbox, Data Streams, and Managed Service for YDB, using official cloud APIs.

## Planned features

### Object Storage

- Per-bucket storage statistics, object counts, and storage class distribution.
- Historical storage usage, API requests, and network traffic metrics.
- Cost estimation and comparison of STANDARD, COLD, and ICE storage classes.
- Storage lifecycle and rotation cost analysis, including minimum retention charges and break-even thresholds.

### Cloud Postbox

- Monthly email consumption and remaining free-tier allowance.
- Actual email delivery service expenses and monthly cost forecasts.

### Data Streams

- Per-stream configuration, usage metrics, and billing details where available.
- Free-tier consumption and cost estimation for provisioned and on-demand modes.
- Actual expenses and monthly cost forecasts.

### Managed Service for YDB

- Per-database configuration and usage metrics for Serverless and Dedicated modes.
- Request Unit (RU) consumption, storage usage, and network traffic monitoring.
- Free-tier consumption, actual billing expenses, and monthly cost forecasts.
- Cost comparison of Serverless and Dedicated modes based on resource consumption.

### Shared financial monitoring

- Current pricing and actual billing expenses across supported services.
- Historical consumption and expenditure reports.
- Unified cost monitoring through official Yandex Cloud APIs.

**Status:** Early development.
