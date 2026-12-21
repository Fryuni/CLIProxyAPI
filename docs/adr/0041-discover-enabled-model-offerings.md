---
status: accepted
---

# List models with an enabled upstream offering

System Information reads `/v1/models`, so discovery uses the names, ownership and capabilities of credentials that still offer each model after exclusions, aliases and prefixes. A disabled auth or wildcard exclusion removes only its own offering. Keep offerings visible through quota and transient cooldowns, including Cloudflare challenges, and preserve rejection deadlines separately across local and peer updates so longer cooldowns cannot extend or mask a denial.
