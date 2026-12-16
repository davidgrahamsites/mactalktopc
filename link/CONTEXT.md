# LAN connection

## Inputs
Use the local IPv4 interfaces, the Mac address field from ../app/actions.go and peer identities from ../state/store.go.

## Process
1. Use active private broadcast interfaces with a valid IPv4 subnet mask.
2. Accept a bare Mac IPv4 address, that address with port 8787 or 49172, or the Mac download link on HTTP port 8787. Accept only the root and /Glidepair.exe paths. Never resolve names or fetch the link.
3. Reject every address assigned to this PC. Match the Mac address against each subnet. On a mismatch, show the PC addresses with prefix lengths. Ask the user to check Wi-Fi and active Ethernet connections.
4. Discover the Mac by broadcast. Recheck the bare IP before each connection on port 49172. Compare TLS identities and bound frames.
5. Report the first private IPv4 interface and subnet to the download service.

6. Release the listener before a local restart. Stop accepting new connections during shutdown.

## Outputs
MacAddress returns a validated IPv4 address or a message for the setup panel. Service provides authenticated peer transport.
PCAddresses lists eligible PC addresses with prefix lengths. Addresses lists bare Mac addresses for copying.

## Human check
Paste the Mac download link into the Windows connection field. Compare the code on both machines.
Try the PC’s own IPv4 address. Check that Glidepair asks for the Mac’s address.
Try 192.168.70.11 from a PC at 10.9.20.22/24. Check that the message shows both addresses and network advice. Join the Mac’s network. Check that the PC shows its new address and accepts the same Mac address.
