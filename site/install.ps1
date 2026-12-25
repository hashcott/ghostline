# Installs Ghostline on Windows 10 and 11 (x64). Paste into PowerShell:
#
#   irm https://hashcott.github.io/ghostline/install.ps1 | iex
#
# It downloads the latest installer from GitHub, checks its SHA-256, runs it
# (Windows asks for administrator rights once) and opens Ghostline.
& {
	$ErrorActionPreference = 'Stop'
	$site = 'https://hashcott.github.io/ghostline/'
	$file = 'ghostline-amd64-installer.exe'
	$releases = 'https://github.com/hashcott/ghostline/releases'
	if ($env:GHOSTLINE_RELEASES_URL) { $releases = $env:GHOSTLINE_RELEASES_URL }
	$version = $env:GHOSTLINE_VERSION

	# throw, not exit: exit would close the window with the message in it.
	function Fail($message) { throw "ghostline: $message" }
	function Get-ReleaseFile($name, $to) {
		curl.exe -fSL --proto-redir '=https' --retry 3 --progress-bar -o $to "$releases/download/v$version/$name"
		if ($LASTEXITCODE -ne 0) { Fail "could not download $name. Check the connection and run the line again." }
	}

	$arch = $env:PROCESSOR_ARCHITECTURE
	if ($env:PROCESSOR_ARCHITEW6432) { $arch = $env:PROCESSOR_ARCHITEW6432 }
	if ($arch -ne 'AMD64') { Fail "Ghostline for Windows is x64 only, and this computer is $arch. See $site" }
	if (Get-Process ghostline -ErrorAction SilentlyContinue) {
		Fail 'Ghostline is running. Update it from inside the app, or quit it from the tray icon and run the line again.'
	}
	if (-not (Get-Command curl.exe -ErrorAction SilentlyContinue)) {
		Fail "this needs Windows 10 1803 or newer. Download the installer instead: $site"
	}

	if (-not $version) {
		$url = curl.exe -fsSLI -o NUL -w '%{url_effective}' "$releases/latest"
		if ($LASTEXITCODE -ne 0) { Fail 'could not reach GitHub. Check the connection and run the line again.' }
		if ("$url" -notmatch '/tag/v([^/]+)$') { Fail "could not find the latest version. See $site" }
		$version = $Matches[1]
	}

	$tmp = Join-Path ([IO.Path]::GetTempPath()) ('ghostline-' + [guid]::NewGuid().ToString('N'))
	New-Item -ItemType Directory $tmp | Out-Null
	try {
		$sums = Join-Path $tmp 'SHA256SUMS'
		$setup = Join-Path $tmp $file
		Get-ReleaseFile 'SHA256SUMS' $sums
		$line = Get-Content $sums | Where-Object { $_ -match "^[0-9a-f]{64} [ *]$([regex]::Escape($file))$" } | Select-Object -First 1
		if (-not $line) { Fail "SHA256SUMS of version $version does not list $file. See $site" }

		Write-Host "Ghostline ${version}: $file"
		Write-Host "By installing you agree to ${site}disclaimer.html"
		Get-ReleaseFile $file $setup

		$sha = [Security.Cryptography.SHA256]::Create()
		$stream = [IO.File]::OpenRead($setup)
		try { $hash = [BitConverter]::ToString($sha.ComputeHash($stream)).Replace('-', '') } finally { $stream.Dispose(); $sha.Dispose() }
		if ($hash -ne $line.Substring(0, 64)) {
			Fail 'checksum mismatch: the download is damaged, and nothing was installed. Run the line again.'
		}

		Write-Host 'Installing. Windows will ask for administrator rights.'
		try { $process = Start-Process $setup -ArgumentList '/S', '/UPDATE' -PassThru } catch {
			Fail "the installer did not start, so nothing was installed. Run the line again and choose Yes. ($($_.Exception.Message))"
		}
		# Not -Wait: it also waits for Ghostline, which the installer opens.
		# Reading Handle now keeps ExitCode readable after the process ends.
		$null = $process.Handle
		$process.WaitForExit()
		if ($process.ExitCode -ne 0 -or -not (Test-Path "$env:ProgramW6432\Ghostline\Ghostline\ghostline.exe")) {
			Fail "setup failed (code $($process.ExitCode)). Your antivirus may have blocked it. Download the installer instead: $site"
		}
		Write-Host "Ghostline $version is installed and opening."
	} finally {
		Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
	}
}
