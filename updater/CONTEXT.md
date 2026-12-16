# Update coordinator

## Inputs
Use the build version, embedded Ed25519 public key, local preference and signed release data from ../feed. Only the local panel and tray can request a check or restart.

## Process
Check once on launch and every six hours when automatic updates are enabled. Serialize checks. Download one newer package into private staging. Wait for Quit or Install & Restart. Close the local services before replacement. Leave installation to ../macinstall or ../wininstall.

## Outputs
Return a progress snapshot, an optional verified install and a local failure notice. Never send pairing data to the update service.

## Human check
Disable automatic updates. Check manually. Turn updates back on and quit with an update ready. Reopen and check the new version, Messages and the pairing. Check Install & Restart separately.
