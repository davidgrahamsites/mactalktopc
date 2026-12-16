# Signed update feed

## Inputs
The caller supplies the pinned Ed25519 public key, a cancellation context and a private staging writer. The release tool in ../packaging/release.py signs the exact bytes of json.Marshal(feed.Release). The JSON envelope has two base64 fields in order, Payload and Signature. Tests generate disposable keys in memory.

## Process
1. Check the fixed Glidepair-update.json asset on the latest GitHub release. Allow 15 seconds or the caller's earlier deadline. Allow up to three HTTPS redirects. Accept only the repository’s tagged release manifest and release asset paths on release-assets.githubusercontent.com or objects.githubusercontent.com.
2. Verify the signature before interpreting the payload. Limit the envelope to 8 KiB. Check the canonical JSON, three numeric version fields, exact asset names and lowercase SHA-256 values. Limit Glidepair-mac-arm64.zip to 128 MiB and Glidepair.exe to 64 MiB.
3. The caller uses Newer to reject an equal or older version. The caller chooses the verified Mac or Windows asset.
4. Download the exact version tag. Stream into the staging writer for at most three minutes. Check the size and SHA-256 before reporting completion.

## Outputs
Check and Verify return a Release. Download returns an error on any failure. Discard the staged file on error. Only a successful download may proceed to ../macinstall or ../wininstall. The update manager owns consent, staging, cleanup and installation.

## Human check
Use a disposable installation one release behind. Check that the offered version matches the published tag. Interrupt a download. Confirm the installed app stays unchanged. Retry and compare the downloaded file with the signed SHA-256 value before installation.
