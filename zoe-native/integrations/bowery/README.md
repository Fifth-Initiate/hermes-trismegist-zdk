# The Bowery — local Hermes extension

A capability-first research network. This fork adds an optional service at the edges of Hermes; it does not alter Hermes' core prompt, tool registry, security checks, model providers or credentials.

Source provenance: Fifth-Initiate, September 26, 2025 signed phase carrier. The exact original arithmetic module is retained under provenance/. The service uses slot n = 4620q + r, with r represented by the residues n mod (4,6,10,14,22). Shared parity and the CRT inverse return the complete address. The origin is slot 0, not a stored person.

## Local use
Requires Node.js 22.13 or later (Node 24 recommended). No npm packages, API keys, cloud storage or network services are required for the Bowery itself.

```sh
cd bowery
npm run check
npm start
```

Open the private loopback URL printed by the process. The browser and MCP use the same default SQLite file in the current OS user's ~/.bowery directory. The server binds only to 127.0.0.1; its URL contains an ephemeral session secret. Do not share it. For different stores use --db and for an explicitly selected identity use --owner. Other local identities are not mutually authenticated on the host: the OS user controls the local file. Do not expose this adapter to the internet.

## Hermes
Merge the entry in hermes-config.example.yaml into the existing Hermes configuration, replacing its path. The local stdio server provides exact address and record operations. The default example is read-only. The optional write tools implement the same authorization-aware record operations as the hosted worker. The user's agent must obtain authorization before contacting another member. Do not install remote OAuth credentials from an upstream repository.

The local service and MCP adapter share the same carrier operations, not two independent implementations. Data remain local. For multiple independent hosts, authenticated transport and member enrollment are a separate network deployment step; a loopback service does not imply a federated network.

## Scope
The fork carries only the Bowery implementation, its exact phase arithmetic and the integration. It contains no private conversations, personal data, research archives, hosted account credentials or existing database rows. See https://hermesagent.com/docs for Hermes MCP configuration.

In this integrated source release, install using zoe-native/install.py; the installer builds the native B++ and twin executables and Cracked Kernel. Private research archive readers are not registered.
