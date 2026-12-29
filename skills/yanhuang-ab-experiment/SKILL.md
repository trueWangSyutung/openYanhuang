---
name: yanhuang-ab-experiment
description: Help YanHuang users create and interpret AB experiments, variants, traffic weights, targeting, metric reporting, confidence intervals, multiple-comparison correction, Bayesian win probability and winner recommendations. Use for experiment setup or result analysis.
---

# YanHuang AB Experiment

## Overview

Guide users from experiment design to a statistically responsible rollout decision.

## Experiment Setup

1. Select the configuration group affected by the experiment.
2. Define a control and one or more treatment variants.
3. Assign traffic weights totaling 100%.
4. Configure targeting by device, version, region or IP group.
5. Define one primary metric and guardrail metrics.
6. Start the experiment only after configuration review.

## Metric Collection

Clients report experiment exposure and conversion through SDK metric APIs. Typical metrics:

- conversion rate
- click-through rate
- checkout completion
- retention
- error rate
- revenue per device

## Reading Results

- Check sample size and run duration before interpreting p values.
- Use the confidence interval to judge practical significance.
- Compare raw p value with Benjamini-Hochberg adjusted p value.
- Bayesian win probability estimates the chance a variant beats control.
- Do not select a winner solely from the largest lift.
- Guardrail degradation can override a positive primary metric.

## Rollout

1. Pause or stop further allocation if guardrails fail.
2. Confirm stable results across days.
3. Publish the winning configuration through approval.
4. Archive the experiment and record the decision.
