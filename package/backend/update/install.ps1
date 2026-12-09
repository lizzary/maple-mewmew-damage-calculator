param([int]$ParentId, [string]$WorkDir, [string]$Helper)
$ErrorActionPreference = 'Stop'
$WorkDir = (Resolve-Path -LiteralPath $WorkDir).ProviderPath
if ((Split-Path -Parent (Resolve-Path -LiteralPath $Helper).ProviderPath) -ne $WorkDir -or
    $WorkDir -eq [IO.Path]::GetPathRoot($WorkDir) -or $WorkDir -eq $PSScriptRoot) {
    throw 'Invalid update directory'
}
$parentProcess = Get-Process -Id $ParentId
$null = $parentProcess.Handle
[IO.File]::WriteAllText((Join-Path $WorkDir 'ready'), '')
$parentProcess.WaitForExit()
Set-Location -LiteralPath $PSScriptRoot
try {
    & $Helper '--apply-staged-maple-update'
    $result = $LASTEXITCODE
    if ($result -eq 0) {
        Remove-Item -LiteralPath $WorkDir -Recurse -Force
    }
} finally {
    Remove-Item -LiteralPath $PSCommandPath -Force
}
exit $result
