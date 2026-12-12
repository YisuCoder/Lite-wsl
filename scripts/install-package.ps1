param(
  [Parameter(Mandatory=$true)][string]$Setup,
  [Parameter(Mandatory=$true)][string]$InstallDir
)
$ErrorActionPreference = 'Stop'
# NSIS requires /D to be the last argument; the rest of the command is the path.
$process = Start-Process -FilePath $Setup -ArgumentList ('/S /D=' + $InstallDir) -Wait -PassThru
if ($process.ExitCode -ne 0) {
  throw ('Installer exited with code ' + $process.ExitCode)
}
