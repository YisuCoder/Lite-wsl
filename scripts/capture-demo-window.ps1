param([Parameter(Mandatory=$true)][string]$Executable,[Parameter(Mandatory=$true)][string]$Output)
$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.Drawing
Add-Type @'
using System;using System.Runtime.InteropServices;
public static class LiteWSLCapture {
 [StructLayout(LayoutKind.Sequential)] public struct RECT{public int Left,Top,Right,Bottom;}
 [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h,out RECT r);
 [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
 [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
 [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h,int c);
 [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr h,IntPtr after,int x,int y,int cx,int cy,uint flags);
}
'@
$runDir=Join-Path ([IO.Path]::GetTempPath()) ('lite-wsl-probe-'+[Guid]::NewGuid().ToString('N'))
[IO.Directory]::CreateDirectory($runDir)|Out-Null
$proc=$null
try{
 $proc=Start-Process -FilePath $Executable -ArgumentList @('--demo','--data-dir',('"'+$runDir+'"')) -PassThru
 $owned=$proc.StartTime
 $deadline=[DateTime]::UtcNow.AddSeconds(25)
 do{Start-Sleep -Milliseconds 200;$proc.Refresh();if($proc.HasExited){throw 'window not available'};$h=$proc.MainWindowHandle}while($h -eq 0 -and [DateTime]::UtcNow -lt $deadline)
 if($h -eq 0){throw 'window not available'}
 [LiteWSLCapture]::ShowWindow($h,5)|Out-Null
 [LiteWSLCapture]::SetWindowPos($h,[IntPtr](-1),0,0,0,0,0x0003)|Out-Null
 for($try=0;$try -lt 20;$try++){
  [LiteWSLCapture]::SetForegroundWindow($h)|Out-Null
  Start-Sleep -Milliseconds 250
  if([LiteWSLCapture]::GetForegroundWindow() -eq $h){break}
 }
 if([LiteWSLCapture]::GetForegroundWindow() -ne $h){throw 'window did not reach the foreground'}
 Start-Sleep -Milliseconds 800
 $r=New-Object LiteWSLCapture+RECT;[LiteWSLCapture]::GetWindowRect($h,[ref]$r)|Out-Null
 $w=$r.Right-$r.Left;$ht=$r.Bottom-$r.Top
 $bmp=New-Object Drawing.Bitmap $w,$ht
 $g=[Drawing.Graphics]::FromImage($bmp)
 $g.CopyFromScreen($r.Left,$r.Top,0,0,$bmp.Size)
 [IO.Directory]::CreateDirectory([IO.Path]::GetDirectoryName($Output))|Out-Null
 $bmp.Save($Output,[Drawing.Imaging.ImageFormat]::Png)
 $g.Dispose();$bmp.Dispose()
 [pscustomobject]@{OwnedPID=$proc.Id;Handle=$h;Rect="$($r.Left),$($r.Top),$w,$ht";Output=$Output;CapturedAt=[DateTime]::UtcNow.ToString('o')}|ConvertTo-Json
}finally{
 if($null -ne $proc){$proc.Refresh();if(-not $proc.HasExited -and $proc.StartTime -eq $owned){Stop-Process -Id $proc.Id -Force;[void]$proc.WaitForExit(5000)};$proc.Dispose()}
 for($i=0;$i -lt 8 -and [IO.Directory]::Exists($runDir);$i++){try{[IO.Directory]::Delete($runDir,$true)}catch{if($i -eq 7){throw};Start-Sleep -Milliseconds 250}}
}
