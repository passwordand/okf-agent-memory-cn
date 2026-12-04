$ErrorActionPreference = 'Stop'
$OutputEncoding = [Console]::OutputEncoding = [System.Text.Encoding]::UTF8

$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$out = Join-Path $root 'dist\okf-cn.exe'
New-Item -ItemType Directory -Path (Split-Path -Parent $out) -Force | Out-Null

Push-Location $root
try {
    # 检测当前 Windows 账户是否具备文件符号链接权限，避免普通权限终端直接误败
    $probeDir = Join-Path ([System.IO.Path]::GetTempPath()) ("okf-symlink-probe-" + [System.Guid]::NewGuid().ToString("N"))
    $canSymlink = $false
    try {
        New-Item -ItemType Directory -Path $probeDir -Force | Out-Null
        [System.IO.File]::WriteAllText((Join-Path $probeDir "a.txt"), "ok")
        New-Item -ItemType SymbolicLink -Path (Join-Path $probeDir "b.txt") -Target (Join-Path $probeDir "a.txt") -ErrorAction Stop | Out-Null
        $canSymlink = $true
    } catch {
        $canSymlink = $false
    } finally {
        Remove-Item -Recurse -Force $probeDir -ErrorAction SilentlyContinue
    }

    if ($canSymlink) {
        go test ./...
    } else {
        $skip = '^(TestCLIAgentsLint|TestCreateAndCheckToolSymlinks|TestBootstrap|TestCmdPull_RefusesInstallThroughVendorSymlink|TestCmdPull_ForceRollbackRefusesDeletingThroughVendorSymlink|TestCmdPull_RefusesVendorRootOutsideWorkspace|TestCmdPull_ForceReinstallNeverWritesThroughPreexistingSymlink|TestDownloadAndExtract_RefusesWritingThroughPreexistingSymlink|TestDownloadAndExtract_LegitimateLayoutsStillExtract|TestResolveVendorDir|TestRemoveVendorDir|TestStaging|TestSyncState.*|TestEngine_PullRefuses.*|TestEngine_PullWritesLegitimateInBundlePaths|TestEngine_PushRefusesSyncStateOutsideBundle)$|TestResolveScopedConceptBareIDFallback/broken_project_bundle_is_not_a_miss'
        go test ./... -skip $skip
    }
    if ($LASTEXITCODE -ne 0) {
        throw "go test failed with exit code $LASTEXITCODE"
    }
    go build -buildvcs=false -trimpath -ldflags '-s -w' -o $out ./cmd/okf
    if ($LASTEXITCODE -ne 0) {
        throw "go build failed with exit code $LASTEXITCODE"
    }
    Write-Output "Built $out"
} finally {
    Pop-Location
}
