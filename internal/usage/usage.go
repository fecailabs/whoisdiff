package usage

const Text = `whoisdiff - raw whois querier, response parser and snapshot differ

usage:
  whoisdiff query --domain DOMAIN [--server HOST] [-p PORT] [--raw] [--thin] [--json] [-o FILE] [-t DUR] [-q] [-nc]
  whoisdiff parse -f FILE [--raw] [--json] [-o FILE]
  whoisdiff reverse --server HOST --query STRING [-p PORT] [--raw] [--json] [-o FILE] [-t DUR] [-q] [-nc]
  whoisdiff diff -a OLD -b NEW [--json] [-o FILE] [-nc]
  whoisdiff -version

modes:
  query    query a domain over tcp 43, print raw or parsed fields, follow one registrar referral unless --thin
  parse    parse a saved whois response offline
  reverse  send a custom reverse query and extract domains from the response
  diff     compare two saved snapshots field by field, exit 1 on differences

flags:
  --server HOST   whois server host or host:port, auto-selected per tld when omitted
  -p PORT         tcp port, default 43
  --raw           print the response or file content untouched
  --thin          do not follow the registrar referral
  --json          emit json instead of text
  -o FILE         write output to FILE instead of stdout
  -t DUR          network timeout, default 10s
  -q              suppress stderr diagnostics
  -nc             disable colour in diff output
  -version        print version and exit

known tld map: com net org io dev sh de uk nl
`
