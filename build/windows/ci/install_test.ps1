# Tests site/install.ps1 the way people run it (irm | iex), on a CI runner:
# it installs the latest release for real, then removes it.
# Run from the repo root: powershell -File build/windows/ci/install_test.ps1
$ErrorActionPreference = 'Stop'
$script = Get-Content -Raw 'site/install.ps1'
$dir = "$env:ProgramFiles\Ghostline\Ghostline"

function Fail($message) { Write-Host "FAIL $message"; exit 1 }
function ExpectThrow($name, $pattern) {
	try { Invoke-Expression $script } catch {
		if ("$_" -notlike $pattern) { Fail "${name}: want $pattern, got $_" }
		Write-Host "ok   $name"
		return
	}
	Fail "${name}: nothing was thrown"
}

if (Test-Path $dir) { Fail "Ghostline is already installed here" }

$arch = $env:PROCESSOR_ARCHITECTURE
$env:PROCESSOR_ARCHITECTURE = 'ARM64'
ExpectThrow 'arm' '*x64 only*'
$env:PROCESSOR_ARCHITECTURE = $arch

# A release in a folder, whose hash does not match.
$rel = Join-Path ([IO.Path]::GetTempPath()) 'ghostline-test-release'
$files = New-Item -ItemType Directory -Force "$rel\download\v9.9.9"
Set-Content "$files\ghostline-amd64-installer.exe" 'not an installer'
Set-Content "$files\SHA256SUMS" (('0' * 64) + '  ghostline-amd64-installer.exe')
$env:GHOSTLINE_RELEASES_URL = ([Uri]$rel).AbsoluteUri
$env:GHOSTLINE_VERSION = '9.9.9'
ExpectThrow 'bad hash' '*checksum mismatch*'
if (Test-Path "$dir\ghostline.exe") { Fail 'bad hash: it was installed anyway' }
Remove-Item Env:GHOSTLINE_RELEASES_URL, Env:GHOSTLINE_VERSION
Remove-Item -Recurse -Force $rel

# The real one. The installer opens Ghostline, which stays open: getting to
# the next line at all is part of the test (the job has a time limit).
Invoke-Expression $script
if (-not (Test-Path "$dir\ghostline.exe")) { Fail "installs: no $dir\ghostline.exe" }
Write-Host 'ok   installs'
$app = $null
for ($i = 0; $i -lt 40 -and -not $app; $i++) {
	Start-Sleep -Milliseconds 500
	$app = Get-Process ghostline -ErrorAction SilentlyContinue
}
if (-not $app) { Fail 'returns while the app is open: Ghostline did not open' }
Write-Host 'ok   returns while the app is open'
ExpectThrow 'already running' '*is running*'

Get-Process ghostline -ErrorAction SilentlyContinue | Stop-Process -Force
Start-Process "$dir\uninstall.exe" -ArgumentList '/S' -Wait
Write-Host 'done'
