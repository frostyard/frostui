# Run from the repository root in a Windows session with a desktop.
$ErrorActionPreference = 'Stop'

$root = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
if ((Get-Location).Path -ne $root) {
    throw 'suite-windows-live: run from the repository root'
}

$work = Join-Path $root 'build/suite-live-windows' ([guid]::NewGuid().ToString('N'))
$temp = Join-Path $work 'temp'
$appData = Join-Path $work 'appdata'
$localAppData = Join-Path $work 'localappdata'
New-Item -ItemType Directory -Force -Path $temp, $appData, $localAppData | Out-Null
Write-Host "suite-windows-live: work directory $work"

$settings = @{
    CGO_ENABLED = '0'
    APPDATA = $appData
    LOCALAPPDATA = $localAppData
    TEMP = $temp
    TMP = $temp
}
$previous = @{}
try {
    foreach ($key in $settings.Keys) {
        $previous[$key] = [Environment]::GetEnvironmentVariable($key)
        [Environment]::SetEnvironmentVariable($key, $settings[$key])
    }

    $program = Join-Path $work 'desktop-live.test.exe'
    Push-Location (Join-Path $root 'suite')
    try {
        go test -c -tags 'integration,production' -o $program ./desktop
        if ($LASTEXITCODE -ne 0) {
            throw "suite-windows-live: build exited with $LASTEXITCODE"
        }
    } finally {
        Pop-Location
    }

    $testOutput = Join-Path $work 'out.log'
    $testErrors = Join-Path $work 'err.log'
    $testArguments = @('-test.v', '-test.count=1', '-test.timeout=90s', '-test.run', '^(TestTheWebViewIsFound|TestWhatTheWindowHearsOfAPress)$')
    $test = Start-Process -FilePath $program -ArgumentList $testArguments -WorkingDirectory (Join-Path $root 'suite/desktop') `
        -NoNewWindow -Wait -PassThru -RedirectStandardOutput $testOutput -RedirectStandardError $testErrors
    Get-Content $testOutput, $testErrors
    if ($test.ExitCode -ne 0) {
        throw "suite-windows-live: test exited with $($test.ExitCode)"
    }
    foreach ($name in 'TestTheWebViewIsFound', 'TestWhatTheWindowHearsOfAPress') {
        if (-not (Select-String -Quiet -Path $testOutput -Pattern "^--- PASS: $name \(")) {
            throw "suite-windows-live: $name did not report a pass"
        }
    }
} finally {
    foreach ($key in $previous.Keys) {
        [Environment]::SetEnvironmentVariable($key, $previous[$key])
    }
}
