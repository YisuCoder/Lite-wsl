# Capture the window of the process this script starts, using PrintWindow:
# no foreground focus and no mouse movement. Only the started process is touched.
param(
  [Parameter(Mandatory = $true)][string]$Executable,
  [Parameter(Mandatory = $true)][string]$Output,
  [string]$ExpectedTitle = 'Lite WSL',
  [string]$Arguments = '--demo'
)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Drawing
Add-Type @'
using System;using System.Runtime.InteropServices;
public static class OwnedWindowCapture {
 public struct RECT {public int Left,Top,Right,Bottom;}
 [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h,out RECT r);
 [DllImport("user32.dll")] public static extern bool PrintWindow(IntPtr h,IntPtr dc,uint flags);
 [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h,out uint id);
}
'@
$taskData = Join-Path ([IO.Path]::GetTempPath()) ('lite-wsl-capture-' + [Guid]::NewGuid().ToString('N'))
[IO.Directory]::CreateDirectory($taskData) | Out-Null
$proc = $null
try {
  $proc = Start-Process -FilePath $Executable -ArgumentList @($Arguments, '--data-dir', ('"' + $taskData + '"')) -PassThru
  $deadline = [DateTime]::UtcNow.AddSeconds(25)
  do { Start-Sleep -Milliseconds 200; $proc.Refresh(); $handle = $proc.MainWindowHandle } while ($handle -eq 0 -and -not $proc.HasExited -and [DateTime]::UtcNow -lt $deadline)
  if ($handle -eq 0) { throw 'No window handle for the started process' }
  [uint32]$ownerID = 0
  [void][OwnedWindowCapture]::GetWindowThreadProcessId($handle, [ref]$ownerID)
  if ($ownerID -ne $proc.Id) { throw 'Window owner does not match the started process' }
  if ($proc.MainWindowTitle -ne $ExpectedTitle) { throw ('Unexpected window title: ' + $proc.MainWindowTitle) }
  Start-Sleep -Milliseconds 1200
  $rect = New-Object OwnedWindowCapture+RECT
  [void][OwnedWindowCapture]::GetWindowRect($handle, [ref]$rect)
  $bmp = New-Object Drawing.Bitmap ($rect.Right - $rect.Left), ($rect.Bottom - $rect.Top)
  $g = [Drawing.Graphics]::FromImage($bmp)
  $dc = $g.GetHdc()
  try { $captured = [OwnedWindowCapture]::PrintWindow($handle, $dc, 2) } finally { $g.ReleaseHdc($dc) }
  if (-not $captured) { throw 'PrintWindow returned false' }
  [IO.Directory]::CreateDirectory([IO.Path]::GetDirectoryName($Output)) | Out-Null
  $bmp.Save($Output, [Drawing.Imaging.ImageFormat]::Png)
  $g.Dispose(); $bmp.Dispose()
  [pscustomobject]@{ OwnedPID = $proc.Id; Title = $proc.MainWindowTitle; PrintWindow = $captured; Output = $Output } | ConvertTo-Json
} finally {
  if ($proc) { $proc.Refresh(); if (-not $proc.HasExited) { Stop-Process -Id $proc.Id -Force }; $proc.Dispose() }
  if ([IO.Directory]::Exists($taskData)) { [IO.Directory]::Delete($taskData, $true) }
}
