## 0.3.0

### Upgrade notes

- The provider sends `Polar-Version: 2026-10` by default. To override it, set `api_version` in the provider block or set `POLAR_API_VERSION`. The provider block takes precedence.
- Remove `issue_funding_enabled`, `seat_based_pricing_enabled`, `revops_enabled`, and `wallets_enabled` from `polar_organization.feature_settings`. Polar no longer supports updating these flags. Existing configurations still load with deprecation warnings.
- Changing `recurring_interval_count` on an existing product can require replacement. Review the Terraform plan before applying.

### New features

- Manage product visibility, billing interval counts, and price tax behavior.
- Preserve numeric and boolean product metadata with `metadata_json`. Configure either `metadata_json` or the existing `metadata` string map.
- Set the organization’s `default_presentment_currency` and a discount’s `max_redemptions_per_customer`.

### Fixes

- Preserve existing `free` price configurations when Polar returns a fixed price of zero.
- Exclude archived prices from product state and avoid reusing them on updates.
- Preserve webhook event names that the Go SDK does not yet recognize during import and refresh.

## 0.1.0 (Unreleased)

FEATURES:

- **New Resource:** `polar_webhook_endpoint` — Manage webhook endpoints with support for raw, Discord, and Slack formats
- **New Resource:** `polar_meter` — Track usage events with configurable filters and aggregation functions
- **New Resource:** `polar_benefit` — Define benefits including custom, Discord, GitHub repository, downloadables, license keys, and meter credits
- **New Resource:** `polar_product` — Manage products with fixed, free, custom, metered, and seat-based pricing models
- **New Data Source:** `polar_meter` — Fetch an existing meter by ID
- **New Data Source:** `polar_benefit` — Fetch an existing benefit by ID
