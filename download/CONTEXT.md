# Windows download

## Inputs
Read the release path and SHA-256 from ../main.go and ../packaging/build.sh. Use the private subnet from ../link/network.go.

## Process
1. Compare the bundled Windows executable with the digest built into the Mac application.
2. Bind a temporary HTTP listener to the chosen private IPv4 address.
3. Serve the verified bytes only to that subnet. Stop on request, expiry or loss of the selected IPv4 address.

## Outputs
Return the LAN URL and SHA-256 to ../app/actions.go. Offer Glidepair.exe at the root and the named download path.

## Human check
Open the displayed URL from Windows and compare the downloaded SHA-256 with the value on the Mac.
