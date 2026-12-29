---
name: yanhuang-device-telemetry
description: Help YanHuang users register devices, monitor survival and active rates, upload KV events, analyze manufacturer brand model OS ROM app version dimensions, reset identifiers, anonymize devices and export telemetry. Use for device management and tracking questions.
---

# YanHuang Device and Telemetry

## Overview

Guide compliant device registration and event analysis.

## Device Lifecycle

```text
privacy consent -> register -> heartbeat -> config/events -> disable/reset/anonymize/delete
```

## Device Dimensions

Analyze devices by:

- manufacturer
- brand
- model
- operating system
- OS version
- ROM version
- application version

Use dimension statistics to identify fragmentation, upgrade coverage and abnormal device populations.

## Event Rules

- Events use key-value properties.
- One property value is limited to 10 MiB.
- A request contains at most 100 events.
- An event contains at most 100 properties.
- Event uploads are idempotent using event/report identifiers.
- Historical events are partitioned by day and subject to retention settings.

## Privacy Operations

- Reset identifier: assign a new server-side identifier without rewriting historical events.
- Anonymize device: clear profile fields and migrate historical events to a random anonymous identifier.
- Hard delete: remove device and telemetry for a deletion request.
- All operations require appropriate permission and create audit records.

## Recommended Event Names

```text
app_open
view_home
view_product
add_cart
checkout_completed
pay_success
feature_error
experiment_exposure
```

Avoid uploading raw account identifiers or sensitive personal information as event properties.
