## Unreleased

ENHANCEMENTS:

- **Provider:** sends the `Polar-Version` header with every request, `2026-10` by default, set with `api_version` or `POLAR_API_VERSION`. Without it, Polar's default version applies and changes on its own (2027-01 on 2027-01-11)

## 0.1.0 (Unreleased)

FEATURES:

- **New Resource:** `polar_webhook_endpoint` — Manage webhook endpoints with support for raw, Discord, and Slack formats
- **New Resource:** `polar_meter` — Track usage events with configurable filters and aggregation functions
- **New Resource:** `polar_benefit` — Define benefits including custom, Discord, GitHub repository, downloadables, license keys, and meter credits
- **New Resource:** `polar_product` — Manage products with fixed, free, custom, metered, and seat-based pricing models
- **New Data Source:** `polar_meter` — Fetch an existing meter by ID
- **New Data Source:** `polar_benefit` — Fetch an existing benefit by ID
