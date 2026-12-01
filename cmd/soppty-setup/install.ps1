param(
    [string]$PayloadDir = "",
    [string]$Version = "0.3.1",
    [string]$SetupPath = "",
    [string]$Dir = "",
    [switch]$Silent,
    [switch]$Uninstall
)

$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing

function Show-Failure([string]$Message) {
    [System.Windows.Forms.MessageBox]::Show($Message, "Soppty 安装程序", 'OK', 'Error') | Out-Null
}

function Get-DefaultInstallDir {
    if (Test-Path -LiteralPath 'D:\') {
        return 'D:\soppty'
    }
    $local = [Environment]::GetFolderPath('LocalApplicationData')
    if ([string]::IsNullOrWhiteSpace($local)) {
        $local = $env:USERPROFILE
    }
    return (Join-Path $local 'Programs\Soppty')
}

function Normalize-InstallDir([string]$Value) {
    $Value = $Value.Trim().Trim('"')
    if ([string]::IsNullOrWhiteSpace($Value)) {
        throw '请选择安装目录。'
    }
    if (-not [IO.Path]::IsPathRooted($Value)) {
        throw '安装目录必须是绝对路径。'
    }
    $Full = [IO.Path]::GetFullPath($Value).TrimEnd('\')
    if ($Full -match '^[A-Za-z]:$') {
        throw '不能直接安装到磁盘根目录，请选择子目录。'
    }
    return $Full
}

function New-SopptyShortcut([string]$LinkPath, [string]$Exe, [string]$Target) {
    $Parent = Split-Path -Parent $LinkPath
    if (-not (Test-Path -LiteralPath $Parent)) {
        New-Item -ItemType Directory -Path $Parent -Force | Out-Null
    }
    $Shell = New-Object -ComObject WScript.Shell
    $Shortcut = $Shell.CreateShortcut($LinkPath)
    $Shortcut.TargetPath = $Exe
    $Shortcut.WorkingDirectory = $Target
    $Shortcut.IconLocation = "$Exe,0"
    $Shortcut.Description = 'Soppty'
    $Shortcut.Save()
}

function Install-Soppty([string]$Target, [bool]$DesktopShortcut, [bool]$LaunchApp) {
    $Target = Normalize-InstallDir $Target
    if ([string]::IsNullOrWhiteSpace($PayloadDir) -or -not (Test-Path -LiteralPath $PayloadDir)) {
        throw '安装包内容不完整。'
    }
    New-Item -ItemType Directory -Path $Target -Force | Out-Null
    Copy-Item -Path (Join-Path $PayloadDir '*') -Destination $Target -Recurse -Force

    $Exe = Join-Path $Target 'soppty.exe'
    if (-not (Test-Path -LiteralPath $Exe)) {
        throw '安装包缺少 soppty.exe。'
    }

    $Uninstaller = Join-Path $Target 'uninstall.exe'
    if (-not [string]::IsNullOrWhiteSpace($SetupPath) -and (Test-Path -LiteralPath $SetupPath)) {
        $Source = (Resolve-Path -LiteralPath $SetupPath).Path
        if (-not [string]::Equals($Source, $Uninstaller, [StringComparison]::OrdinalIgnoreCase)) {
            Copy-Item -LiteralPath $Source -Destination $Uninstaller -Force
        }
    }

    $Programs = [Environment]::GetFolderPath('Programs')
    New-SopptyShortcut (Join-Path $Programs 'Soppty.lnk') $Exe $Target
    $DesktopLink = Join-Path ([Environment]::GetFolderPath('Desktop')) 'Soppty.lnk'
    if ($DesktopShortcut) {
        New-SopptyShortcut $DesktopLink $Exe $Target
    } elseif (Test-Path -LiteralPath $DesktopLink) {
        Remove-Item -LiteralPath $DesktopLink -Force -ErrorAction SilentlyContinue
    }

    $Key = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\Soppty'
    New-Item -Path $Key -Force | Out-Null
    Set-ItemProperty -Path $Key -Name DisplayName -Value 'Soppty' -Force
    Set-ItemProperty -Path $Key -Name DisplayVersion -Value $Version -Force
    Set-ItemProperty -Path $Key -Name Publisher -Value 'Soppty contributors' -Force
    Set-ItemProperty -Path $Key -Name InstallLocation -Value $Target -Force
    Set-ItemProperty -Path $Key -Name DisplayIcon -Value $Exe -Force
    Set-ItemProperty -Path $Key -Name UninstallString -Value ('"' + $Uninstaller + '"') -Force
    Set-ItemProperty -Path $Key -Name QuietUninstallString -Value ('"' + $Uninstaller + '" --silent') -Force
    Set-ItemProperty -Path $Key -Name NoModify -Value 1 -Type DWord -Force
    Set-ItemProperty -Path $Key -Name NoRepair -Value 1 -Type DWord -Force

    if ($LaunchApp) {
        Start-Process -FilePath $Exe -WorkingDirectory $Target | Out-Null
    }
}

function Uninstall-Soppty([string]$Target, [bool]$Quiet) {
    if ([string]::IsNullOrWhiteSpace($Target)) {
        if ([string]::IsNullOrWhiteSpace($SetupPath)) {
            throw '找不到卸载目录。'
        }
        $Target = Split-Path -Parent $SetupPath
    }
    $Target = Normalize-InstallDir $Target
    if (-not $Quiet) {
        $Answer = [System.Windows.Forms.MessageBox]::Show(
            "确定要从下面目录卸载 Soppty？``$Target",
            '卸载 Soppty', 'YesNo', 'Question')
        if ($Answer -ne 'Yes') {
            return
        }
    }

    $Exe = Join-Path $Target 'soppty.exe'
    try {
        $Running = Get-Process -Name soppty -ErrorAction SilentlyContinue
        if ($Running) {
            $Running | Where-Object { $_.Path -eq $Exe } | Stop-Process -Force -ErrorAction SilentlyContinue
        }
    } catch {
    }

    $ProgramsLink = Join-Path ([Environment]::GetFolderPath('Programs')) 'Soppty.lnk'
    Remove-Item -LiteralPath $ProgramsLink -Force -ErrorAction SilentlyContinue
    $DesktopLink = Join-Path ([Environment]::GetFolderPath('Desktop')) 'Soppty.lnk'
    Remove-Item -LiteralPath $DesktopLink -Force -ErrorAction SilentlyContinue
    Remove-Item -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\Soppty' -Recurse -Force -ErrorAction SilentlyContinue

    if (-not $Quiet) {
        [System.Windows.Forms.MessageBox]::Show(
            "Soppty 已卸载。``用户数据仍在 %APPDATA%\soppty。",
            'Soppty', 'OK', 'Information') | Out-Null
    }

    $Kill = 'ping 127.0.0.1 -n 3 >nul & rmdir /s /q "' + $Target + '"'
    Start-Process -FilePath $env:ComSpec -ArgumentList '/c', $Kill -WindowStyle Hidden | Out-Null
}

if ($Uninstall) {
    try {
        if ([string]::IsNullOrWhiteSpace($Dir)) {
            $Dir = Split-Path -Parent $SetupPath
        }
        Uninstall-Soppty -Target $Dir -Quiet:$Silent.IsPresent
        exit 0
    } catch {
        Show-Failure $_.Exception.Message
        exit 1
    }
}

if ($Silent) {
    try {
        if ([string]::IsNullOrWhiteSpace($Dir)) {
            $Dir = Get-DefaultInstallDir
        }
        Install-Soppty -Target $Dir -DesktopShortcut $false -LaunchApp $false
        exit 0
    } catch {
        [IO.File]::WriteAllText((Join-Path $env:TEMP 'soppty-setup-error.txt'), $_.Exception.ToString())
        exit 1
    }
}

[System.Windows.Forms.Application]::EnableVisualStyles()
$Form = New-Object System.Windows.Forms.Form
$Form.Text = "Soppty $Version 安装程序"
$Form.ClientSize = New-Object System.Drawing.Size(560, 270)
$Form.FormBorderStyle = 'FixedDialog'
$Form.MaximizeBox = $false
$Form.MinimizeBox = $false
$Form.StartPosition = 'CenterScreen'
$Form.Font = New-Object System.Drawing.Font('Segoe UI', 9)

$Label = New-Object System.Windows.Forms.Label
$Label.Text = '安装目录：'
$Label.Location = New-Object System.Drawing.Point(20, 22)
$Label.Size = New-Object System.Drawing.Size(100, 24)
$Form.Controls.Add($Label)

$PathBox = New-Object System.Windows.Forms.TextBox
$PathBox.Location = New-Object System.Drawing.Point(20, 50)
$PathBox.Size = New-Object System.Drawing.Size(410, 26)
$PathBox.Text = Get-DefaultInstallDir
$Form.Controls.Add($PathBox)

$Browse = New-Object System.Windows.Forms.Button
$Browse.Text = '浏览...'
$Browse.Location = New-Object System.Drawing.Point(440, 48)
$Browse.Size = New-Object System.Drawing.Size(100, 30)
$Form.Controls.Add($Browse)

$DesktopShortcut = New-Object System.Windows.Forms.CheckBox
$DesktopShortcut.Text = '创建桌面快捷方式'
$DesktopShortcut.Location = New-Object System.Drawing.Point(20, 94)
$DesktopShortcut.Size = New-Object System.Drawing.Size(220, 24)
$DesktopShortcut.Checked = $true
$Form.Controls.Add($DesktopShortcut)

$LaunchAfter = New-Object System.Windows.Forms.CheckBox
$LaunchAfter.Text = '安装完成后启动 Soppty'
$LaunchAfter.Location = New-Object System.Drawing.Point(20, 122)
$LaunchAfter.Size = New-Object System.Drawing.Size(220, 24)
$LaunchAfter.Checked = $true
$Form.Controls.Add($LaunchAfter)

$Status = New-Object System.Windows.Forms.Label
$Status.Text = '选择一个可写目录；默认优先使用 D:\soppty。'
$Status.Location = New-Object System.Drawing.Point(20, 158)
$Status.Size = New-Object System.Drawing.Size(520, 36)
$Status.ForeColor = [System.Drawing.Color]::DimGray
$Form.Controls.Add($Status)

$Install = New-Object System.Windows.Forms.Button
$Install.Text = '安装'
$Install.Location = New-Object System.Drawing.Point(350, 215)
$Install.Size = New-Object System.Drawing.Size(90, 32)
$Form.Controls.Add($Install)

$Cancel = New-Object System.Windows.Forms.Button
$Cancel.Text = '取消'
$Cancel.Location = New-Object System.Drawing.Point(450, 215)
$Cancel.Size = New-Object System.Drawing.Size(90, 32)
$Cancel.DialogResult = 'Cancel'
$Form.Controls.Add($Cancel)
$Form.AcceptButton = $Install
$Form.CancelButton = $Cancel

$Browse.Add_Click({
    $Dialog = New-Object System.Windows.Forms.FolderBrowserDialog
    $Dialog.Description = '选择 Soppty 安装目录'
    $Dialog.ShowNewFolderButton = $true
    if (Test-Path -LiteralPath $PathBox.Text) {
        $Dialog.SelectedPath = $PathBox.Text
    }
    if ($Dialog.ShowDialog($Form) -eq 'OK') {
        $PathBox.Text = $Dialog.SelectedPath
    }
})

$Install.Add_Click({
    try {
        $Target = Normalize-InstallDir $PathBox.Text
        if (Test-Path -LiteralPath (Join-Path $Target 'soppty.exe')) {
            $Answer = [System.Windows.Forms.MessageBox]::Show(
                "目录里已经有 Soppty，覆盖安装？``$Target",
                '覆盖安装', 'YesNo', 'Question')
            if ($Answer -ne 'Yes') {
                return
            }
        }
        $Form.Cursor = [System.Windows.Forms.Cursors]::WaitCursor
        $Install.Enabled = $false
        $Browse.Enabled = $false
        $Status.Text = '正在安装...'
        [System.Windows.Forms.Application]::DoEvents()
        Install-Soppty -Target $Target -DesktopShortcut $DesktopShortcut.Checked -LaunchApp $LaunchAfter.Checked
        [System.Windows.Forms.MessageBox]::Show(
            "Soppty 已安装到`$Target",
            '安装完成', 'OK', 'Information') | Out-Null
        $Form.Close()
    } catch {
        [System.Windows.Forms.MessageBox]::Show($_.Exception.Message, '安装失败', 'OK', 'Error') | Out-Null
        $Status.Text = '安装失败，请检查目录是否可写。'
    } finally {
        $Form.Cursor = [System.Windows.Forms.Cursors]::Default
        $Install.Enabled = $true
        $Browse.Enabled = $true
    }
})

$Form.Add_Shown({ $PathBox.Focus() | Out-Null })
[void]$Form.ShowDialog()
