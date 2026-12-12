$ErrorActionPreference = 'Stop'
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class DpiInfo {
    [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
    [DllImport("user32.dll")] public static extern IntPtr GetDC(IntPtr h);
    [DllImport("gdi32.dll")] public static extern int GetDeviceCaps(IntPtr h, int i);
    [DllImport("user32.dll")] public static extern int GetSystemMetrics(int i);
    [DllImport("shcore.dll")] public static extern int GetDpiForMonitor(IntPtr m, int t, out uint x, out uint y);
    [DllImport("user32.dll")] public static extern IntPtr MonitorFromPoint(int x, int y, int f);
}
'@
[DpiInfo]::SetProcessDPIAware() | Out-Null
$dc = [DpiInfo]::GetDC([IntPtr]::Zero)
$dpi = [DpiInfo]::GetDeviceCaps($dc, 88)
$w = [DpiInfo]::GetSystemMetrics(0)
$h = [DpiInfo]::GetSystemMetrics(1)
$mon = [DpiInfo]::MonitorFromPoint(0, 0, 2)
$dx = 0; $dy = 0
$hr = [DpiInfo]::GetDpiForMonitor($mon, 0, [ref]$dx, [ref]$dy)
"raw_screen=${w}x${h}"
"device_dpi=$dpi"
"scale=" + ([math]::Round($dpi / 96.0, 2))
"monitor_dpi=${dx}x${dy} hr=$hr"
Get-CimInstance -ClassName Win32_VideoController | ForEach-Object { "gpu=" + $_.Name + " current=" + $_.CurrentHorizontalResolution + "x" + $_.CurrentVerticalResolution }
Get-CimInstance -Namespace root\wmi -ClassName WmiMonitorBasicDisplayParams | ForEach-Object { "monitor_diag_cm=" + $_.MaxHorizontalImageSize + "x" + $_.MaxVerticalImageSize }
Add-Type -AssemblyName System.Windows.Forms
[System.Windows.Forms.Screen]::AllScreens | ForEach-Object { "screen=" + $_.DeviceName + " bounds=" + $_.Bounds.ToString() + " primary=" + $_.Primary }
