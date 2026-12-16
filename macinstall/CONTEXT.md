# Mac update installation

## Inputs
Apply receives the local ZIP path, the lowercase SHA-256 digest from the verified release manifest, the target version and a restart flag. The caller owns feed authentication, the download and stopping the local server. The installed app supplies its signing requirement.

## Process
1. Locate the running Glidepair.app on a writable local volume. Reject translocation, links in the bundle path and a different app owner.
2. Make a private staging folder beside the app. Hash the ZIP while copying. Check the digest before unpacking.
3. Extract only ordinary files and directories in Glidepair.app/Contents. Limit the ZIP to 128 MiB, expanded contents to 256 MiB and entries to 256. Use a plain ZIP without metadata folders.
4. Verify both bundles with codesign. Check the existing Apple Development designated requirement, bundle ID, executable, ARM64 architecture, version and app icon.
5. Swap the verified bundle into place atomically. Check the installed path before any requested restart. Restore the previous app if verification or restart fails. Remove staging after success or rollback. Keep the recovery folder if rollback itself fails.

## Outputs
Apply returns nil after installation. The caller exits immediately. Errors stop the upgrade. The caller resumes its own services on failure. This package never changes permissions in System Settings, application data, the Windows download or the update feed.

## Human check
Use a disposable installation on a Mac. Confirm a modified ZIP leaves the app in place. Install a newer approved build. Check the same app path, icon, launch, input access and paired device. Confirm there is no previous bundle left. Verify that a read-only volume fails without requesting administrator rights.
