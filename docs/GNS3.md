# GNS3 labs

Open **GNS3** in the [dashboard](../README.md#try-the-dashboard).
Use it to check whether a saved audit agrees with the intended wiring of
an authorized lab. A cable in a project cannot establish forwarding,
neighbor identity or VLAN configuration on its own.

## Choose a demo project

The selector beside **Import .gns3** offers four offline layouts from
[MIT-licensed GNS3 projects](../THIRD_PARTY_NOTICES.md#gns3-project-layouts).

| Project | Nodes | Cables | Try this |
| --- | ---: | ---: | --- |
| VLAN and trunking | 7 | 5 | Follow SW1 Gi0/3 to SW2. R1 has no cable in the source. |
| Router on a stick | 7 | 6 | Inspect L2SW1 Gi1/0 and its link to R1. |
| Wired LAN | 3 | 2 | Follow both switch ports to the PCs. |
| Redundant OSPF and HSRP | 7 | 7 | Follow the two paths from R2 to Switch1. |

These examples preserve wiring and port labels. They contain no appliance
images, startup configurations or matching audit captures. Select **Enlarge**
on a narrow screen to scroll through the map and **Fit map** to see it all.
Use the synthetic projects below for matched findings.

## Try the two synthetic audits

- Select **Arcade Lab → Compare Arcade Lab**. Select DIST-01 on the map or
  in the keyboard-accessible node list. Five of six cables have reciprocal
  evidence. The DIST-02 to SW-03 cable remains unconfirmed.
- Select **Two-switch lab** and choose **Missing VLAN** under **Synthetic
  audit**. The allowed lists differ while native VLANs match. Switch to
  **Silent peer** to see why one observation cannot confirm a cable.
  All eleven two-switch scenarios use the same intended wiring.

The demo uses synthetic data. It can read a local project file without
contacting a controller. Keep real project data private.

## Import a file

Choose **Import .gns3** and select the uncompressed JSON project. Extract
portable archives first. The browser reads the file locally and keeps
names, identifiers, node types, positions, cables, port labels, adapter
and port numbers, and suspended cable flags. Runtime state is unknown.
The viewer does not load appliance images, console credentials or
startup configurations. Limits are 4 MiB, 256 nodes and 512 cables.

If an import fails, the previous view stays available. Check for duplicate
identifiers, reused ports or links pointing to deleted nodes. Export the
project again after saving changes.

## Read an open project from a controller

Use the connected dashboard with an authorized controller. Set the base
URL in the launcher environment before starting NULLTRACE. For a local
controller exposing the v2 API on port 3080, use the following commands.

**Linux**

```sh
export NULLTRACE_GNS3_URL=http://127.0.0.1:3080/v2
./nulltrace.sh start
```

**Windows PowerShell**

```powershell
$env:NULLTRACE_GNS3_URL = 'http://127.0.0.1:3080/v2'
.\nulltrace.ps1 start
```

Use `restart` if already running. Match the configured API suffix
(`/v2` or `/v3`) to the server. Remote connections require HTTPS with
a trusted certificate. HTTP accepts numeric loopback addresses only.
Redirects, embedded credentials, custom paths and query parameters are
disabled. If authentication is required, supply `NULLTRACE_GNS3_AUTH`
as a complete Basic or Bearer authorization header through a private
process environment. Use a dedicated account with read access only to
approved projects. Never paste credentials into URLs or share the
environment. Refresh expired credentials and restart the launcher.
Unset both settings and restart to disable controller access.

Choose **List projects**, select an open project, then use **Refresh
wiring** after changes. Open closed projects in GNS3 first. NULLTRACE
only requests projects, nodes and links. It never starts appliances or
changes project state. Node and link reads are separate. Retry if the
topology changed during retrieval.

## Compare evidence

In connected mode select **Evidence site → Saved job**. Confirm the site
and audit date. Unique node names that exactly match device IDs are
mapped automatically. Select a node and use **Audit device** to change
its mapping. Unmap a device before assigning it to another node.

| Result | Interpretation |
| --- | --- |
| Observed | Reciprocal evidence matches both device IDs and both interface labels. Review the saved VLAN findings separately. |
| Unmapped | One or both endpoints need a device assignment. |
| Unobserved | No matching pair of devices appears in the audit. |
| Ports unknown / Check ports | Labels are missing or disagree with observed interfaces. Adapter numbers alone cannot identify a switch port. |
| Unconfirmed / Ambiguous ports | Evidence is incomplete, conflicting or ambiguous. No findings are attached to the cable. |

The viewer recognizes Gi and Fa abbreviations. Additional confirmed
connections between mapped devices appear below the wiring. A suspended
cable can still match an older audit. Node runtime reflects the last
controller read. Neither source updates automatically.

**History** retains five previous views in tab memory. Changing
wiring clears audit selection and mappings. Reloading or disconnecting
clears the session. **Save review** downloads a static HTML copy of the
wiring comparison. Treat names, port labels, job IDs and findings as
private. PostgreSQL keeps the original audits separately.

## Validation status

Automated tests cover synthetic projects, mocked controller responses
and saved PostgreSQL evidence. See the [GNS3 endpoint reference](https://api.gns3.net/en/latest/endpoints.html)
and [offline scoring guide](VALIDATION.md). Live controller versions and
appliance images remain unverified.

For a controlled run, record the authorized project alias, controller
version, image version, port labels and independently expected outcomes.
Compare a saved project and controller view against the same wiring.
Record missing and ambiguous evidence separately. Review differences
before making compatibility claims. Keep real project files and
credentials outside the repository.
