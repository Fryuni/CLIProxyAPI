---
status: accepted
---

# List models with an enabled upstream offering

System Information reads `/v1/models`, so discovery uses the names, ownership and capabilities of credentials that still offer each model after exclusions, aliases and prefixes. A disabled auth or wildcard exclusion removes only its own offering. Keep quota and transient cooldowns visible, including Cloudflare challenges, but hide rejected offerings until their own retry deadline even when a longer model or credential quota still prevents routing.
