---
name: yanhuang-analytics-export
description: Help YanHuang users run controlled SQL analysis, build conversion funnels, calculate retention, analyze event properties and export devices, events or experiment metrics as JSON or CSV. Use for analytics dashboard and reporting questions.
---

# YanHuang Analytics and Export

## Overview

Use governed analytics features instead of direct production database access.

## SQL Analysis

- Only one `SELECT` statement is accepted.
- DML, DDL, COPY, locking and transaction statements are rejected.
- Queries may access only allowlisted analytics tables.
- Results are limited and executed with a statement timeout.
- Use a read-only analytics database connection when configured.

Example:

```sql
SELECT manufacturer, COUNT(*) AS devices
FROM devices
GROUP BY manufacturer
ORDER BY devices DESC;
```

## Funnels

Define ordered event steps and a conversion window. Example:

```text
view_product -> add_cart -> checkout_completed
```

Review device count, step conversion and dropoff. Add property filters only when they match the analysis goal.

## Retention

Use first event or registration date as the cohort and calculate return activity on days 1, 3, 7, 14 and 30. Compare cohorts by app version, device model or experiment variant.

## Event Properties

Aggregate property values to discover:

- top categories
- missing values
- abnormal payloads
- conversion differences
- event quality issues

## Export

- Choose table, fields, project, environment and time range.
- Export fields must come from the server allowlist.
- Use CSV for spreadsheet analysis and JSON for programmatic processing.
- Apply the shortest useful retention and smallest necessary field set.
