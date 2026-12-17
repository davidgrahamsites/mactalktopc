# Persistent identity

## Inputs
../DECISIONS.md

## Process
1. Create or load the install key.
2. Store a verified peer, desk preferences and two random Messages pairing values. Remember separate ShareText and ShareMedia choices for the approved peer. Clear the choice and pairing values on Forget. Never store clipboard text.

New installations place Windows on the left. Respect the stored Flip value when reopening an existing installation.

Store DisableUpdates in the local settings. Missing values enable automatic checks. Never share this setting with the paired computer.

## Outputs
store.go and per-user private settings

## Human check
Restart and check the same device is remembered. Forget it and confirm both clipboard choices are off.
