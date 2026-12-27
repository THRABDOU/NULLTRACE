# NULLTRACE v0.1.0-experimental

## First time? Open the dashboard

1. [Download the dashboard ZIP](https://github.com/THRABDOU/NULLTRACE/archive/refs/tags/v0.1.0-experimental.zip)
   and extract it once. Open the folder containing `scripts`, `web` and `go.mod`.
2. Install [Node.js 24 or newer with npm](https://nodejs.org/en/download)
   if you don't already have it. Open a terminal in that folder.
3. Run the following command and keep the terminal open.

```sh
node scripts/launcher.mjs demo
```

Wait for the local address. Open [Arcade Lab](http://127.0.0.1:4173/?demo=1)
and select **Start guided tour**. After **Finish tour**, choose **Export report**
and **Download** to save a sample report. Press **Ctrl+C** in the terminal to
stop. Repeat step 3 to start again.

**That's all you need for the demo.** See the [full walkthrough](https://github.com/THRABDOU/NULLTRACE#start-here)
for help or the [desktop launcher](https://github.com/THRABDOU/NULLTRACE#desktop-launcher)
to save your own inventory.

The `.tar.gz` downloads below are for terminal users. If you already have
`nulltrace-lab`, running the executable by itself prints **Usage**. You
can run the sample audit below or use the ZIP above to open the demo.

## Choose an archive

Use the [Linux](#linux) or [Windows PowerShell](#windows-powershell)
steps for a terminal test. You need no database, API key or switch.
The samples use fictional devices. Use a regular user account.

If you already extracted and verified the files, open a terminal in
`nulltrace-lab` and skip to **Run the test** for your platform.

### Linux

**Check your folder first.** Run `pwd` and `ls`. If you downloaded the
archive into `~/Documents`, use this table to find your next step.

| What you see | What to do |
| --- | --- |
| The `.tar.gz` file and `SHA256SUMS` | Start at step 2. |
| `nulltrace-linux-amd64` and sample JSON files | You already extracted the program. If the checks passed, go to step 4. |
| An empty `nulltrace-lab/nulltrace-lab` | Run `cd ..` once and check `ls` again. |
| `scripts`, `web` and `go.mod` | This is the source folder. Use the [dashboard guide](https://github.com/THRABDOU/NULLTRACE#try-the-dashboard) to open the browser demo. |

The two files named `SHA256SUMS` check different things. The one beside
the download checks the archive. The one inside `nulltrace-lab` checks the
extracted files. You only need to extract the archive once.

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
