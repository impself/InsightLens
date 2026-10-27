param([switch]$Background)

$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path -Parent $PSScriptRoot
$binaryPath = Join-Path $projectRoot 'build\InsightLens.exe'
if (-not (Test-Path -LiteralPath $binaryPath)) {
    throw '请运行 scripts/build.ps1 构建 Windows 应用'
}
$envPath = Join-Path $projectRoot '.env'
if ($Background) {
    Start-Process -FilePath $binaryPath -ArgumentList @('--env', ('"{0}"' -f $envPath)) -WorkingDirectory $projectRoot -WindowStyle Hidden
    return
}

# Windows GUI 程序通过独立管道把日志交给当前终端。
$startInfo = [System.Diagnostics.ProcessStartInfo]::new()
$startInfo.FileName = $binaryPath
$startInfo.Arguments = '--env "{0}"' -f $envPath
$startInfo.WorkingDirectory = $projectRoot
$startInfo.UseShellExecute = $false
$startInfo.CreateNoWindow = $true
$startInfo.WindowStyle = [System.Diagnostics.ProcessWindowStyle]::Hidden
$startInfo.RedirectStandardError = $true
$startInfo.StandardErrorEncoding = [System.Text.UTF8Encoding]::new($false)
$process = [System.Diagnostics.Process]::new()
$process.StartInfo = $startInfo
try {
    if (-not $process.Start()) {
        throw '启动 InsightLens 失败'
    }
    $pendingLine = $process.StandardError.ReadLineAsync()
    while ($true) {
        if (-not $pendingLine.Wait(200)) { continue }
        $line = $pendingLine.GetAwaiter().GetResult()
        if ($null -eq $line) { break }
        Write-Output $line
        $pendingLine = $process.StandardError.ReadLineAsync()
    }
    $process.WaitForExit()
    if ($process.ExitCode -ne 0) {
        throw ('InsightLens 退出，退出码：{0}' -f $process.ExitCode)
    }
} finally {
    $process.Dispose()
}
