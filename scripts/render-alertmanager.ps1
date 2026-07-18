# Renders alerts/alertmanager.yml.tpl -> alerts/alertmanager.yml using env vars.
# Supported: ALERT_SLACK_WEBHOOK_URL, ALERT_SLACK_CHANNEL, ALERT_EMAIL_TO,
# ALERT_EMAIL_FROM, SMTP_HOST, SMTP_PORT, SMTP_USERNAME, SMTP_PASSWORD, ALERT_WEBHOOK_URL

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$tpl = Join-Path $root 'alerts\alertmanager.yml.tpl'
$out = Join-Path $root 'alerts\alertmanager.yml'

if (-not (Test-Path $tpl)) {
  Write-Error "Template not found: $tpl"
}

$content = Get-Content -Raw $tpl
$replacements = @{
  '${ALERT_SLACK_WEBHOOK_URL}' = $env:ALERT_SLACK_WEBHOOK_URL
  '${ALERT_SLACK_CHANNEL}'     = $(if ($env:ALERT_SLACK_CHANNEL) { $env:ALERT_SLACK_CHANNEL } else { '#alerts' })
  '${ALERT_EMAIL_TO}'          = $env:ALERT_EMAIL_TO
  '${ALERT_EMAIL_FROM}'        = $env:ALERT_EMAIL_FROM
  '${SMTP_HOST}'               = $env:SMTP_HOST
  '${SMTP_PORT}'               = $(if ($env:SMTP_PORT) { $env:SMTP_PORT } else { '587' })
  '${SMTP_USERNAME}'           = $env:SMTP_USERNAME
  '${SMTP_PASSWORD}'           = $env:SMTP_PASSWORD
  '${ALERT_WEBHOOK_URL}'       = $env:ALERT_WEBHOOK_URL
}

foreach ($key in $replacements.Keys) {
  $value = $replacements[$key]
  if ($null -eq $value) { $value = '' }
  $content = $content.Replace($key, $value)
}

Set-Content -Path $out -Value $content -Encoding utf8
Write-Host "Rendered $out"
