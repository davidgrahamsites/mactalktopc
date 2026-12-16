# Windows update installation

## Inputs
The Windows app calls Cleanup on startup. Its update coordinator calls Apply with the verified release payload path, lowercase SHA-256, signed version and restart choice. The coordinator verifies the signed manifest and version before calling Apply.

## Process
1. Record the running executable's identity. Match it again before changing files.
2. Copy the payload to a private file in the same folder. Check the digest and x64 GUI image before moving anything.
3. Rename the running file and publish the staged file. Never replace a file already at either destination.
4. Start the new executable without arguments if requested. On failure, restore the old file when its name is free.
5. Remove the old file on the next launch only if both file IDs and the old file’s SHA-256 match the recorded name.

## Outputs
The updated Windows executable keeps its original path. Apply returns an error if installation or restart fails. Other systems cannot install a Windows update.

## Human check
Use a disposable Windows 11 profile. Run a test build named Glidepair (1).exe. Check that a verified update restarts under the same name. Confirm the old copy disappears and nearby files stay unchanged. Deny write access and check the original still opens.
