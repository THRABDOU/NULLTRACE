# NULLTRACE v0.1.0-experimental

Use this build for offline investigation and authorized lab evaluation.
It includes the VLAN audit CLI, an embedded dashboard, GNS3 project import,
PostgreSQL history and optional read-only Team View.

## Choose an archive

| Platform | Archive | Executable |
| --- | --- | --- |
| Windows x86-64 | `nulltrace-v0.1.0-experimental-windows-amd64.tar.gz` | `nulltrace-windows-amd64.exe` |
| Linux x86-64 | `nulltrace-v0.1.0-experimental-linux-amd64.tar.gz` | `nulltrace-linux-amd64` |

Download the matching archive and the separate `SHA256SUMS` file from the
same release. Use a new private directory and a regular user account.
Compare the archive hash with the corresponding entry before extracting.
The archives are unsigned. A checksum detects corruption, but anyone who
can replace both files can also replace the checksum.

### Linux

```sh
sha256sum -c --ignore-missing SHA256SUMS
```

Confirm that the Linux archive is listed as OK. Then run

```sh
mkdir -m 700 nulltrace-lab
tar -xzf nulltrace-v0.1.0-experimental-linux-amd64.tar.gz -C nulltrace-lab
cd nulltrace-lab
sha256sum -c SHA256SUMS && chmod 700 nulltrace-linux-amd64 && ./nulltrace-linux-amd64 audit --offline mismatch
```

### Windows PowerShell

```powershell
$archive = 'nulltrace-v0.1.0-experimental-windows-amd64.tar.gz'
$hash = (Get-FileHash -Algorithm SHA256 -LiteralPath $archive).Hash
if ((Get-Content SHA256SUMS) -notcontains "$hash  $archive") { throw 'Archive checksum mismatch' }
New-Item -ItemType Directory -Path nulltrace-lab -ErrorAction Stop | Out-Null
tar -xzf $archive -C nulltrace-lab
if ($LASTEXITCODE) { throw 'Extraction failed' }
Set-Location nulltrace-lab
Get-Content SHA256SUMS -ErrorAction Stop | ForEach-Object {
    $expected, $file = $_ -split '  ', 2
    if ((Get-FileHash -Algorithm SHA256 -LiteralPath $file -ErrorAction Stop).Hash -ne $expected) {
        throw "Checksum mismatch for $file"
    }
}
.\nulltrace-windows-amd64.exe audit --offline mismatch
```

## What to expect

**FAIL is the expected audit result.** The two synthetic switches disagree
about VLAN 30. The offline command needs no Go, Node.js, database, device
credentials or network connection. Try `audit --offline matching` for a pass.

For persistent history, follow the [database setup](https://github.com/THRABDOU/NULLTRACE/blob/v0.1.0-experimental/docs/SETUP_DATABASE.md)
and [desktop sign-in](https://github.com/THRABDOU/NULLTRACE/blob/v0.1.0-experimental/docs/API.md#desktop-sign-in)
instructions with the extracted executable. The source launcher is separate.
Before an upgrade, verify a backup in a separate database and retain the
previous program. If rollback is necessary, stop the candidate and use the
previous program with the restored pre-upgrade database. Preserve the newer
database for any changes made since the backup.

## Limits

- No physical switch, firmware version or live GNS3 appliance is certified.
  Only use live operations with explicit authorization and verified host keys.
- The operator dashboard stays on loopback. Team View is off by default
  and requires a trusted HTTPS certificate. Physical phone trust and scanning
  still need independent testing.
- Hosted Windows tests use a restricted application search path. Interactive
  desktop sign-in and a Windows installation without development tools remain
  unverified. Protect local history, unencrypted backups and exported reports.
