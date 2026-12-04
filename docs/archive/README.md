# Phoenix archive

Discord can move or remove Phoenix builds, and Sunbird's site can disappear
with it. This directory records what was frozen and where it lives.

## Releases

| Tag | Build | Files |
| --- | --- | --- |
| [`phoenix-2498`](https://github.com/ArthurSimin/phoenix-installer/releases/tag/phoenix-2498) | `0.1.0.2498` (Sunbird-supported) | six `.distro` packages + `SHA256SUMS-2498` |
| [`phoenix-2.0.2`](https://github.com/ArthurSimin/phoenix-installer/releases/tag/phoenix-2.0.2) | `2.0.2` (newer than Sunbird supports) | six `.distro` packages + `SHA256SUMS-2.0.2` |

Both are marked pre-release so they never become the installer's "latest"
download.

## Files here

- `2498.json`, `2.0.2.json` — the builds, sizes and URL forms.
- `SHA256SUMS-2498`, `SHA256SUMS-2.0.2` — checksums of each release's files.
- `SHA256SUMS` — everything originally fetched, including Sunbird's install
  scripts and Windows launchers.

The installer checks these hashes before it unpacks anything.
