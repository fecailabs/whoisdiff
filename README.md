# whoisdiff

Raw WHOIS querier, response parser and snapshot differ for authorised domain
intelligence. whoisdiff speaks the WHOIS line protocol on TCP 43 directly,
parses registry and registrar responses into stable fields, and reports field
level changes between two saved snapshots. Zero third party dependencies.

## Features

- `query`: TCP 43 client with automatic per-TLD server selection, port and
  timeout control, raw passthrough and one automatic registrar referral hop
  for thin registry responses (`--thin` disables the follow-up)
- `parse`: offline parsing of saved WHOIS responses into registrar, abuse
  contact, dates, statuses, name servers and registrant fields
- `reverse`: custom reverse queries against any server with domain extraction
  from the response
- `diff`: field level comparison of two snapshots with `old -> new` reporting
  and exit code 1 when differences exist
- `--json` output for every mode, `-o FILE` redirection, quiet mode and
  optional colour in diff output

## Install

```bash
go install github.com/fecailabs/whoisdiff@latest
```

Build from source:

```bash
git clone https://github.com/fecailabs/whoisdiff
cd whoisdiff
go build -o whoisdiff .
```

## Usage

### query

```bash
whoisdiff query --domain example.com
whoisdiff query --domain example.com --server whois.verisign-grs.com -p 43
whoisdiff query --domain example.com --thin          # skip referral follow-up
whoisdiff query --domain example.com --raw           # print the response untouched
whoisdiff query --domain example.com --json -o out.json
```

Parsed output (fields with no data are omitted):

```
$ whoisdiff query --domain example.com
domain:          example.com
registrar:       Example Registrar, Inc.
registrar url:   https://www.registrar.example
abuse email:     abuse@registrar.example
iana id:         168
created:         2020-01-01T12:00:00Z
updated:         2024-06-02T09:30:00Z
expires:         2025-01-01T12:00:00Z
registrant org:  Example Organisation Ltd
status:          clientDeleteProhibited
status:          clientTransferProhibited
nameserver:      ns1.example.com
nameserver:      ns2.example.com
referral server: whois.registrar.example
```

When the response contains a `Registrar WHOIS Server:` (or `Whois Server:`)
line, whoisdiff queries that referral server for the full thick record and
merges it over the thin registry data. Use `--thin` to keep only the first
response. Exactly one referral hop is performed.

### parse

Offline parsing of a saved response, same rendering as `query`:

```bash
whoisdiff parse -f saved.txt
whoisdiff parse -f saved.txt --json
whoisdiff parse -f saved.txt --raw      # pass the file content through untouched
```

### reverse

Send a custom reverse query string to a server and extract the domain names
found in the response (lowercased, deduplicated, sorted):

```bash
whoisdiff reverse --server whois.some-registry.example --query "Name=SomeCompany"
whoisdiff reverse --server 127.0.0.1:4143 --query "Name=SomeCompany" --raw
```

```
$ whoisdiff reverse --server whois.some-registry.example --query "Name=SomeCompany"
acme-online.net
acmecloud.io
```

### diff

Compare two saved snapshots field by field:

```bash
whoisdiff diff -a snapshot-old.txt -b snapshot-new.txt
whoisdiff diff -a snapshot-old.txt -b snapshot-new.txt --json
```

```
$ whoisdiff diff -a snapshot-old.txt -b snapshot-new.txt
expiry: 2025-01-01T00:00:00Z -> 2026-02-03T00:00:00Z
nameserver removed: ns3.example.com
status added: clientHold
```

Compared fields, in report order: domain, registrar, registrar url, abuse
email, IANA ID, created, updated, expiry, registrant org, name servers
(removed then added), statuses (removed then added). Exit code is 1 whenever
differences exist, so it plugs directly into shell checks and cron jobs.

## Flags

| Flag | Applies to | Meaning |
| --- | --- | --- |
| `--server HOST` | query, reverse | WHOIS server host or `host:port`; query auto-selects per TLD when omitted |
| `-p PORT` | query, reverse | TCP port, default 43 |
| `--raw` | query, parse, reverse | print the response or file content untouched |
| `--thin` | query | do not follow the registrar referral |
| `--json` | all | emit JSON instead of text |
| `-o FILE` | all | write output to FILE instead of stdout |
| `-t DUR` | query, reverse | network timeout, default 10s |
| `-q` | all | suppress stderr diagnostics |
| `-nc` | diff | disable colour |
| `-version` | global | print version and exit |

## Exit codes

- `0`: success, or no differences in diff mode
- `1`: runtime failure (connection, unknown TLD, unreadable file) or
  differences found in diff mode
- `2`: usage error (missing or invalid flags)

## Server selection

`query` resolves the server from the domain's TLD using this built-in map,
unless `--server` is given:

| TLD | Server |
| --- | --- |
| com | whois.verisign-grs.com |
| net | whois.verisign-grs.com |
| org | whois.publicinterestregistry.net |
| io | whois.nic.io |
| dev | whois.nic.google |
| sh | whois.nic.sh |
| de | whois.denic.de |
| uk | whois.nic.uk |
| nl | whois.domain-registry.nl |

Unknown TLD without `--server` fails with a clear error, for example:
`whoisdiff: no known whois server for tld "zz"; pass --server`.

## JSON output

Every mode emits machine readable JSON with `--json`:

```json
{
  "server": "whois.verisign-grs.com:43",
  "referral_server": "whois.registrar.example",
  "referral_followed": true,
  "domain": "example.com",
  "registrar": "Example Registrar, Inc.",
  "registrar_url": "https://www.registrar.example",
  "registrar_abuse_email": "abuse@registrar.example",
  "registrar_iana_id": "168",
  "created": "2020-01-01T12:00:00Z",
  "updated": "2024-06-02T09:30:00Z",
  "expires": "2025-01-01T12:00:00Z",
  "statuses": ["clientDeleteProhibited", "clientTransferProhibited"],
  "name_servers": ["ns1.example.com", "ns2.example.com"],
  "registrant_org": "Example Organisation Ltd"
}
```

`parse` emits the same fields without the server metadata. `reverse` emits
`{"server", "query", "domains", "count"}`. `diff` emits
`{"differences": [{"field", "kind", "old", "new"}], "count"}`.

## Parsing rules

- Keys are matched case-insensitively; known aliases across registries are
  handled (`Creation Date`, `Registered on`, `Registry Expiry Date`,
  `Expiry date`, `Nserver`, `paid till`, and others)
- Status values keep the flag only: ICANN epp URLs attached to a status are
  stripped, multi-word statuses are preserved
- Name servers are lowercased, deduplicated and reduced to the hostname when
  an IP address is attached
- Nominet style responses with values on the following line are parsed
- The `Last update of whois database` timestamp is never mistaken for the
  domain's updated date
- Malformed input parses to an empty record instead of failing

## Snapshot workflow

A typical monitoring loop for domains you are authorised to track:

```bash
whoisdiff query --domain example.com --json -o "snapshots/$(date +%F)-example.json.txt"
whoisdiff diff -a "snapshots/2026-12-25-example.json.txt" -b "snapshots/2026-12-26-example.json.txt" || notify
```

## Scope

whoisdiff is for authorised security testing and research. Only use it against
systems you own or are explicitly permitted to assess.

## Checks

```bash
go test ./...
go vet ./...
gofmt -l .
```

`gofmt -l .` must print nothing.

## License

MIT, see [LICENSE](LICENSE).
