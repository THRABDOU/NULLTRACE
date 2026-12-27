# Team View

**Sharing is off by default.** “Local preview · Sharing off” means only you
can see the preview. You can always save a redacted HTML copy.
The development executable and connected dashboard support QR invitations.
The browser-only demo started with npm or the demo launcher supports local
preview and export only. The public v0.1.0-experimental executable requires
connected mode and [manual configuration](#configure-an-authorized-lan).

## Invite a teammate

1. On an authorized private network, open **Team View** and review the
   preview. Choose **Set up QR sharing**. Select the private IPv4 address
   on the subnet you share with your teammate. Keep port 9443 if available.
2. For first use, expand **How to get a certificate** and choose
   **Download certificate request**. Give only `nulltrace-team.csr` to
   your network administrator. Ask for a PEM server certificate chain for
   that IP, signed by an authority both computers or phones already trust.
   If you cannot get one, use **Save redacted HTML** instead.
3. Save the returned chain as `team-chain.pem` in the folder shown in
   Team View. Keep `team-key.pem` private on this computer. The wizard
   reuses this key for later requests. On Linux the folder and key should
   be accessible only to you (permissions 700 and 600 respectively).
4. Choose **Check certificate**. This leaves sharing off. After a restart
   you can repeat the check with the existing files for the same IP.
   If the address changed, request a certificate covering the new IP.
5. Choose **Start LAN sharing → Create invitation** and follow the
   [approval steps](#start-and-manage-a-session). If the phone shows
   a certificate warning, stop and ask your administrator to check trust.
   Choose **Stop sharing** when finished. Exiting the demo also stops it.

The wizard needs no environment variables. If your administrator already
configured the address and certificate, go straight to **Start LAN sharing**.

## Try the preview

1. Open **Overview** or **Topology** with an audit selected, then choose
   **Team View**. In the synthetic Arcade Lab, expect seven nodes, five
   confirmed connections out of six and two failed checks.
2. In **GNS3**, open **Team View** before attaching an audit to see planned
   wiring. Choose **Compare Arcade Lab** and reopen the preview to see
   findings for confirmed matches.
3. Review the contents before choosing **Save redacted HTML**. The export
   captures the preview at the time you opened it. Close and reopen it to
   reflect new evidence. The file works offline and has no automatic expiry.

## What the preview includes

The preview uses numbered aliases scoped to one view. It includes the
node count, connected pairs, confirmation and suspension flags, evidence
category, partial audit status and allowed or native VLAN check outcomes.
An unknown peer has no assigned alias. The GNS3 preview includes checks
for matched cables only. The number of failures can differ from the full
audit when a project shows only part of the network.

Device and project names, inventory IDs, addresses, port labels, VLAN
numbers, exception reasons, timestamps, raw evidence and credentials
are excluded. **The connection pattern and results can still identify a
network.** Review the preview before distributing a copy. Anyone who
has the downloaded file can keep it. The separate **Export report** and
**Save review** actions produce more detailed reports.

## Configure an authorized LAN

Use a trusted private network. Choose the operator computer’s private
IPv4 address and an available port from 1024 to 65535. The address must
belong to a local interface. The viewer must connect from the same subnet.
Wildcard addresses, public addresses, hostnames and loopback are excluded.

Obtain a TLS server certificate from your organization’s certificate
authority. It must list the chosen IPv4 address in an IP subject
alternative name. Supply the PEM certificate chain with the leaf first
and a matching PEM private key readable only by the operator. The
operator’s trust store must validate the chain. The viewer also needs
to trust the issuing authority. Start with more than 30 minutes of
certificate validity remaining. Do not bypass browser certificate warnings.

For manual configuration, the following examples use placeholder addresses and paths. Replace them
with your approved values before launching. Keep these variables separate
from the normal API listen address.

**Linux**

```sh
export NULLTRACE_TEAM_ADDR=192.168.1.20:9443
export NULLTRACE_TEAM_CERT="$HOME/.config/nulltrace/team-chain.pem"
export NULLTRACE_TEAM_KEY="$HOME/.config/nulltrace/team-key.pem"
./nulltrace.sh start
```

**Windows PowerShell**

```powershell
$env:NULLTRACE_TEAM_ADDR = '192.168.1.20:9443'
$env:NULLTRACE_TEAM_CERT = "$env:LOCALAPPDATA\NULLTRACE-TLS\team-chain.pem"
$env:NULLTRACE_TEAM_KEY = "$env:LOCALAPPDATA\NULLTRACE-TLS\team-key.pem"
.\nulltrace.ps1 start
```

Use `restart` for an existing installation. Manual operators can set the
same variables before running the embedded dashboard’s `serve` command.
Configuration alone leaves the port closed. NULLTRACE does not install
certificates, configure firewall rules or change network settings.

## Start and manage a session

1. Open **Team View** in the standalone or connected dashboard and review the redacted
   content. Select **Review progress**, then **Start LAN sharing**.
2. Choose **Create invitation**. Have one teammate scan the QR code or
   send them the link privately. The QR code is generated locally.
   The link exposes the viewer host address and a one-use invitation.
   Avoid screenshots and shared clipboard history.
3. The teammate selects **Request access**. Ask them to read back the
   ten-character code and match it to a waiting request before choosing
   **Approve**. Deny any unexpected request. A waiting viewer sees no
   audit data. Create a fresh invitation for each additional viewer.
4. Use **Manage viewers** to check the active count or **Revoke** an
   individual viewer. The indicator remains visible across dashboard tabs.
5. Reopen **Team View** to take a fresh snapshot. Choose the progress
   label and **Publish this preview**. Approved viewers receive the new
   snapshot immediately over their existing connection. Navigating the
   operator dashboard alone never publishes a change. A different site
   or GNS3 project requires a new session.
6. Choose **Stop sharing** before leaving the network. This disconnects
   viewers and closes the port. Disconnecting the operator also stops
   sharing. Unset the three variables and restart to remove the option.

| Limit | Behavior |
| --- | --- |
| Invitation | One outstanding link, valid for up to two minutes. Replacing or canceling invalidates the previous link. |
| Approval | Waiting requests expire after two minutes. The code identifies a particular browser request. |
| Capacity | Up to 12 waiting and approved viewers combined. |
| Session | Ends after 30 minutes or 90 seconds without an operator heartbeat. A sleeping operator device may end sharing early. |
| Connection | A refresh, network interruption or new tab requires a fresh invitation. No viewer credentials are saved. |
| Snapshot | Up to 4,096 nodes, 512 connections and two checks per connection within a 64 KiB operator request. |

The viewer clears its display when access ends or the stream times out.
An already delivered update can still be copied, photographed or saved.
The viewer does not have inventory, audit execution, collection, raw
report or administrative endpoints.

## Troubleshooting

| Symptom | Check |
| --- | --- |
| Setup instructions appear instead of a start button | Use connected mode. Confirm the launcher received all three variables and the address belongs to this host. Restart after network changes. |
| Start fails | Check the port, certificate chain, IP subject alternative name, expiry and key permissions. Local preview still works. |
| Phone cannot reach the viewer | Confirm the same subnet, Wi-Fi client isolation, TLS trust and your organization’s network policy. Keep the operator API private. |
| Unexpected code or used invitation | Deny the request, cancel any outstanding invitation and issue a fresh link privately. |
| File or preview shows old findings | Close and reopen the preview, then publish the reviewed update. |

See [Milestone 6 tests](TESTING.md#milestone-6--team-view) for the
synthetic verification procedure. Physical phone scanning and independent
device trust still need validation on the intended network.
