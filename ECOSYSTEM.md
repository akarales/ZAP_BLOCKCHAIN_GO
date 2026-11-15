<!-- Copied from ZAP_AGI_OPS/ECOSYSTEM.md by scripts/sync_ecosystem.sh. Do not edit this copy: edit the source, then run the sync. -->

# The Zap ecosystem: reference (updated 2026-11-15)

The one list of ZapAGI's products, what each is, its status and where it
lives. Public pages (zapagi.com/ecosystem, karales.com, LinkedIn) take
their wording from here. **A product's status changes here first.**

This file is the source. Every Zap repository has a copy (`ECOSYSTEM.md`,
marked as a copy) made by `scripts/sync_ecosystem.sh`; edit only this one,
then run the sync (`--check` reports stale copies).

Owner decisions 2026-11-04: the operating system is written **ZAPIX**;
Zap Blockchain appears on public pages as "in development, testnet only",
with no token, price, sale or investment wording until the legal review.
Retired names, never used: "ZapAGI Cloud", "ZapCloud", "zapchat AGI",
"ZapChat AGI" (renamed 2026-10-31).

## The company

**ZapAGI Inc.**, a South Dakota corporation; zapagi.com. Engineering,
audits and consulting for AI systems, and the maker of everything below.
Public address: 401 E 8th St, PMB 211, Ste 214, Sioux Falls, SD 57103,
USA; +1 (929) 628-3390; info@zapagi.com (`company/OFFICIAL_INFO.md`).

## Products

| Product | What it is | Status | Where |
|---|---|---|---|
| **Zap Cloud** | The AI-native business platform (SaaS): Overbrain chat and agents, websites and stores, the business system (ERPNext, run for the customer), business email, voice, the media library and UGC Studio, and open-source apps from ZapAGI's reviewed catalog; each workspace on its own isolated machine in ZapAGI's datacenter | **Live**; signups currently join a waitlist. Plans: Starter $49, Pro $149, Business $399 per month | zapagi.ai; repo `ZAP_RUNTIME` |
| **Zap Cloud Enterprise** | Zap Cloud built and deployed into the customer's own GCP, AWS or Azure account, for SOC 2, ISO 27001 and HIPAA programs (it runs inside the customer's audited environment; ZapAGI holds no certification) | **Planned**, not sold | — |
| **Zap Runtime** | The platform software Zap Cloud runs on: control plane, provisioning, agents, websites, mail, voice; Rust | **Live** (runs Zap Cloud); source-available (Business Source License 1.1), not open source | `ZAP_RUNTIME` |
| **UGC Studio** | Zap's studio for short marketing videos: brief, script, AI shots, your own recordings with captions from your voice, editing, final video; part of every Zap Cloud account | **Live** in Zap Cloud; open source (MIT) once published (today inside `ZAP_RUNTIME`, `crates/zap-ugc-studio`) | zapagi.ai |
| **Zap AGI** | Local AI platform: multi-agent orchestration on your own machine; connects to and controls a Zap Cloud account, and can use a local GPU as a gateway to lower Zap Cloud costs; Rust and Python | **In development**; to be released as open source (MIT); until then its license file says "All Rights Reserved" and the repository is private | `ZAP_AGI` (github.com/ZapAGI/ZAP_AGI) |
| **ZAPIX** | The AI-native operating system: an Ubuntu-based Linux distribution where the user states an intent and an agent kernel does the work; planned editions Developer, AI, Security, Minimal | **In development**: architecture and build system done, first prototype ISO next | `ZAPIX`, whitepaper `ZAPIX-Whitepaper` |
| **Zap Blockchain** | A post-quantum blockchain: ML-DSA-87 signatures (NIST FIPS 204), BFT consensus; a second client in Go for client diversity | **In development, testnet only** | `ZAP_BLOCKCHAIN`, `ZAP_BLOCKCHAIN_GO` |
| **Zap Quantum Vault** | Offline, air-gapped cold vault: ML-DSA-87 and ML-KEM-1024 keys, YubiKey second factor, transfers by QR code | **In development** | `ZAP_QUANTUM_VAULT` |
| **Zap Online Vault** | Desktop warm wallet that signs transactions and hands cold storage to the Quantum Vault by QR code | **In development** | `ZAP_ONLINE_VAULT` |
| **Zap Explorer** | Real-time block explorer for Zap Blockchain | **In development** | `ZAP_Blockchain_Explorer` |

## Principles (what every product follows)

- **Closed only where it must be:** the platform (Zap Runtime) is
  ZapAGI's; the applications people run on it are open source.
- **Every open-source app is reviewed and approved** before it can run in
  a Zap Cloud workspace (license, source, security record); customers
  can still install their own software on their own machine (SSH), at
  their own risk.
- **Isolated by default:** each customer's machines can't reach other
  customers or ZapAGI's internal network (enforced on every node since
  2026-11-15).
- **Data with ZapAGI, not a big cloud:** Zap Cloud runs in ZapAGI's own
  datacenter; backups go to ZapAGI's own second server. Enterprise is the
  exception by design: the customer's own cloud account.
- **AI that asks first:** actions with consequences wait for approval;
  every action is recorded.

## How they fit together

- **Zap Cloud** is the product people buy today; **Zap Runtime** is the
  software under it, on ZapAGI's own servers.
- **Zap AGI** runs locally and connects to a Zap Cloud account; **ZAPIX**
  is the operating system built around that agent model.
- **Zap Blockchain** and its tools (the two vaults, the explorer) are
  research and development; they are not part of Zap Cloud.

## Wording for public pages

- One-line description: "ZapAGI builds the Zap ecosystem: Zap Cloud, the
  AI-native business platform, and the Zap Runtime underneath it; Zap AGI,
  a local AI platform; ZAPIX, an AI-native operating system; and a
  post-quantum blockchain with its vaults and explorer."
- Status words: **Live**, **Planned**, **In development** (with "testnet
  only" for the blockchain). Never "launching soon", dates, test counts or
  user numbers on public pages unless they are in `marketing/facts.md`.
- Link: zapagi.com/ecosystem.
