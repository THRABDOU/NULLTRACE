$ErrorActionPreference = 'Stop'
if (!(Get-Command node.exe -ErrorAction SilentlyContinue) -or ([version](node.exe -p process.versions.node)).Major -lt 24) {
    throw 'Install Node.js 24 or newer with npm, then reopen PowerShell.'
}
& node.exe (Join-Path $PSScriptRoot 'scripts/launcher.mjs') @args
exit $LASTEXITCODE
