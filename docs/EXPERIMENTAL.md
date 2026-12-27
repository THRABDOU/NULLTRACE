# NULLTRACE v0.1.0-experimental

## Do you want the browser dashboard?

Use the [dashboard setup guide](https://github.com/THRABDOU/NULLTRACE#install-from-source).
The browser demo runs from the source folder with Node.js and npm.
The [desktop launcher](https://github.com/THRABDOU/NULLTRACE#desktop-launcher)
also sets up a local database for saved history.

**The downloads below are command-line programs.** Running the file
without a command displays an error and a list of commands. This is
expected for this version. Double-clicking it won't start the dashboard.

## Choose an archive

Use the [Linux](#linux) or [Windows PowerShell](#windows-powershell)
steps for a terminal test. You need no database, API key or switch.
The samples use fictional devices. Use a regular user account.

If you already extracted and verified the files, open a terminal in
`nulltrace-lab` and skip to **Run the test** for your platform.

### Linux

**1. Download both files into the same new folder.**

- [Linux x86-64 archive](https://github.com/THRABDOU/NULLTRACE/releases/download/v0.1.0-experimental/nulltrace-v0.1.0-experimental-linux-amd64.tar.gz)
- [SHA256SUMS](https://github.com/THRABDOU/NULLTRACE/releases/download/v0.1.0-experimental/SHA256SUMS)

**2. Open a terminal in that folder.** Check the download.

```sh
sha256sum -c --ignore-missing SHA256SUMS
```

Continue only if the Linux archive is listed as **OK**.

**3. Extract and verify the program.** Run the whole block once.

```sh
mkdir -m 700 nulltrace-lab &&
tar -xzf nulltrace-v0.1.0-experimental-linux-amd64.tar.gz -C nulltrace-lab &&
cd nulltrace-lab &&
sha256sum -c SHA256SUMS &&
chmod 700 nulltrace-linux-amd64
```

Every file should say **OK**. Stay in this terminal.

**4. Run the test.**

```sh
./nulltrace-linux-amd64 audit --offline matching
```

Look for **Assessment: PASS**. [What the results mean](#what-to-expect)

### Windows PowerShell

**1. Download both files into the same new folder.**

- [Windows x86-64 archive](https://github.com/THRABDOU/NULLTRACE/releases/download/v0.1.0-experimental/nulltrace-v0.1.0-experimental-windows-amd64.tar.gz)
- [SHA256SUMS](https://github.com/THRABDOU/NULLTRACE/releases/download/v0.1.0-experimental/SHA256SUMS)

**2. Open PowerShell in that folder.** Check the download.

```powershell
$archive = 'nulltrace-v0.1.0-experimental-windows-amd64.tar.gz'
$hash = (Get-FileHash -Algorithm SHA256 -LiteralPath $archive -ErrorAction Stop).Hash
if ((Get-Content SHA256SUMS -ErrorAction Stop) -notcontains "$hash  $archive") { throw 'Archive checksum mismatch' }
Write-Output 'Archive OK'
```

Continue only if you see **Archive OK** and no errors.

**3. Extract and verify the program.** Run the whole block once.

```powershell
& {
    New-Item -ItemType Directory -Path nulltrace-lab -ErrorAction Stop | Out-Null
    tar -xzf nulltrace-v0.1.0-experimental-windows-amd64.tar.gz -C nulltrace-lab
    if ($LASTEXITCODE) { throw 'Extraction failed' }
    Set-Location nulltrace-lab -ErrorAction Stop
    Get-Content SHA256SUMS -ErrorAction Stop | ForEach-Object {
        $expected, $file = $_ -split '  ', 2
        if ((Get-FileHash -Algorithm SHA256 -LiteralPath $file -ErrorAction Stop).Hash -ne $expected) {
            throw "Checksum mismatch for $file"
        }
    }
    Write-Output 'Files OK'
}
```

Continue only if you see **Files OK**. Stay in this PowerShell window.

**4. Run the test.**

```powershell
.\nulltrace-windows-amd64.exe audit --offline matching
```

## What to expect

| What you see | What it means |
| --- | --- |
| `Assessment: PASS` | The two sample switches agree. The test worked. |
| `Assessment: FAIL` after running `mismatch` | The example deliberately allows VLAN 30 on only one switch. The test worked. |
| The command prompt returns | The audit finished. There is no background server to stop. |
| `error: expected version` followed by `Usage` | You ran the file without a command. Copy the full line in step 4. |
| A checksum error | Stop. Download both files again from the same release into a new folder. |

The archives are unsigned. Checksums detect corruption but cannot establish
authenticity if someone replaces both the download and its checksum.

## Advanced setup with your own PostgreSQL database

The executable includes a dashboard server. To use it with an existing
database, follow [manual setup](https://github.com/THRABDOU/NULLTRACE#connect-to-stored-data).
For a new installation, use the desktop launcher linked above.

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
