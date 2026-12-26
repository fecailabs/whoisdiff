# Changelog

All notable changes to whoisdiff are documented in this file.

## 0.1.0 - 2026-12-26

Initial release.

### Added

- `query` mode: raw WHOIS client over TCP 43 with per-TLD server
  auto-selection (com, net, org, io, dev, sh, de, uk, nl), `--server` and
  `-p` overrides, `-t` timeout control, `--raw` passthrough, and one
  automatic registrar referral hop for thin responses (`--thin` disables it).
- `parse` mode: offline parsing of saved WHOIS responses into registrar,
  registrar url, abuse email, IANA ID, dates, statuses, name servers and
  registrant organisation fields, with registry-specific key aliases and
  status/name server normalisation.
- `reverse` mode: custom reverse queries against a chosen server with
  domain extraction (lowercased, deduplicated, sorted) from the response.
- `diff` mode: field level snapshot comparison covering dates, registrar,
  abuse email, IANA ID, registrant organisation, name servers and statuses,
  reporting `old -> new` values and exiting 1 when differences exist.
- `--json` machine readable output for every mode, `-o FILE` output
  redirection, `-q` quiet mode and `-nc` colour control for diff output.
- Offline test suite with fake WHOIS TCP servers, verisign, IANA,
  modern-registry and Nominet style fixtures.
