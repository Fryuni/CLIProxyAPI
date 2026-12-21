---
status: accepted
---

# List models with an enabled upstream offering

System Information reads `/v1/models`, so discovery must reflect the models each enabled credential publishes after its exclusions, aliases and prefixes. A disabled auth or wildcard exclusion removes only that offering, and another provider can still publish the same name. Keep models listed through quota and transient cooldowns, including Cloudflare challenges, but hide disabled, permission-denied and unsupported offerings until access returns or their rejection expires, even when a longer credential quota still prevents routing.
