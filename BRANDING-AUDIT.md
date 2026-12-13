# Hermon Knowledge One branding audit

Run `scripts/branding-audit.sh` at the repository root. The check scans text and paths in tracked and unignored new files, including hidden configuration. Use `--all` to list every finding, `--limit N` to cap the list, or `--quiet` for exit status only.

The audit rejects residual WeKnora product names, the former Go owner, old image namespace and common malformed repository names. It preserves the original notices and historical baseline, the WeKnoraCloud provider and endpoint, the external ClawHub package and its environment variables, and the server's legacy environment alias. See [upstream attribution](UPSTREAM-ATTRIBUTION.md).

Binary artwork and screenshots require visual review. The audit does not establish ownership or availability of any remote repository, package or image.

See [migration notes](docs/parity/REBRAND-MANIFEST.md) for changes affecting installations and integrations.
