# Release verification · Final plan

1. Keep saved placement across a restart. Start with Edge switching disarmed. Test Local only, Screen clicks, held input on Stop, mixed peers and instructions on either side.
2. Run the race suite, Mac and Windows vet, Windows build, panel fixtures and architecture checks. Build from one source commit on the release Mac. Check the Mac requirement, both icons and both update payloads.
3. Push matching branches. Tag the source. Compare the names, sizes and SHA-256 values of Glidepair.exe, Glidepair-mac-arm64.zip, their two .sha256 files and Glidepair-update.json. Leave the draft private if verification fails.
4. Publish the release. Use the public update client for both downloads. Upgrade the available Mac. Check its bundle, icon, version and launch. Record the Windows installation and real hardware checks separately. On failure keep local control and do not reset the pairing or grant access automatically.
5. Record results and sync both branches. Verify local and GitHub heads. Keep only the current build after verification. Budget one build and one public download per platform. Retry only if a check fails.

See [release evidence](../../evidence/pointer-release.md).
