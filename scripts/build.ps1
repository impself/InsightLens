param([switch]$DebugBuild)

$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path -Parent $PSScriptRoot
Push-Location -LiteralPath $projectRoot
try {
    Push-Location -LiteralPath (Join-Path $projectRoot 'frontend')
    try {
        bun install --frozen-lockfile
        if ($LASTEXITCODE -ne 0) { throw '安装前端依赖失败' }
        bun run build
        if ($LASTEXITCODE -ne 0) { throw '构建应用界面失败' }
    } finally {
        Pop-Location
    }

    $outputDir = Join-Path $projectRoot 'build'
    New-Item -ItemType Directory -Path $outputDir -Force | Out-Null
    $binaryPath = Join-Path $outputDir 'InsightLens.exe'
    $buildFlags = '-H=windowsgui -s -w -X github.com/egoist/mygo.packageName=InsightLens -X github.com/egoist/mygo.packageIdentifier=local.insightlens.app -X github.com/egoist/mygo.packageVersion=0.1.0'
    if ($DebugBuild) {
        go build -ldflags $buildFlags -o $binaryPath .
    } else {
        go build -tags mygo_noinspector -ldflags $buildFlags -o $binaryPath .
    }
    if ($LASTEXITCODE -ne 0) { throw '构建 Windows 应用失败' }
    $licenseDirectory = Join-Path $outputDir 'licenses'
    New-Item -ItemType Directory -Path $licenseDirectory -Force | Out-Null
    foreach ($dependency in @('github.com/go-ego/gse', 'github.com/vcaesar/cedar')) {
        $moduleDirectory = go list -m -f '{{.Dir}}' $dependency
        if ($LASTEXITCODE -ne 0) { throw '读取分词依赖目录失败' }
        $licenseName = ($dependency.Split('/')[-1]) + '-LICENSE'
        Copy-Item -LiteralPath (Join-Path $moduleDirectory 'LICENSE') -Destination (Join-Path $licenseDirectory $licenseName) -Force
    }
    Copy-Item -LiteralPath (Join-Path $projectRoot '.env.example') -Destination (Join-Path $outputDir '.env.example') -Force
    Write-Output ('已生成：{0}' -f $binaryPath)
} finally {
    Pop-Location
}
