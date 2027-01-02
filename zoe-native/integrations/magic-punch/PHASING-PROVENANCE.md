# Public implementation note

Native phase and checkpoint continuity: private host-owned directory, exclusive lock and atomic checksummed same-build native flash, with data-only colony and priority state. Fresh initialization stays at zero. Restore does not replay. The explicit wake phrase changes phase only and conveys no authentication or approval; phased-out mutation is blocked. Installer registers the chosen Hermes home state directory; the explicit phase.py host entry uses that same configured process. No saved user state included.
