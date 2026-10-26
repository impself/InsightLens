$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path -Parent $PSScriptRoot
$binaryPath = Join-Path $projectRoot 'build\InsightLens.exe'
if (-not (Test-Path -LiteralPath $binaryPath)) {
    throw '请运行 scripts/build.ps1 构建 Windows 应用'
}
$envPath = Join-Path $projectRoot '.env'
Start-Process -FilePath $binaryPath -ArgumentList @('--env', ('"{0}"' -f $envPath)) -WorkingDirectory $projectRoot -WindowStyle Hidden
