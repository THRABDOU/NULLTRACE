# Local dashboard

## Investigate a training case

In demo mode choose **Browse labs**. Start with **Missing VLAN** and select
**Inspect command output**. Compare line 5 of each switch's trunk table.
Select **Port dispute**
to investigate conflicting CDP reports or **Control pair** to see how an
allowed list differs from forwarding state.

The eleven scenarios use synthetic records from the offline CLI. Each has
one observation per switch, so use Arcade Lab for a historical comparison.
Arcade uses illustrative command tables derived from simulated records.
In a finding select **Jump to evidence**. A highlighted number counts from
the first row of that command's output, including headers and blank rows.
For example, line 3 in DIST-01's Arcade CDP table identifies SW-01 on
Gi0/2 with remote port Gi0/1. The numbering restarts for each command.
Connected mode retains parsed observations and references only. It cannot
reproduce the original device transcript.

## Take the tour

In the demo, choose Arcade Lab and click **Start guided tour** in Overview.
The six steps use the same controls as an investigation. Follow Next or
switch tabs to jump to a step. Use Back to revisit a step and the close
button to exit. Each page has a guide button to resume from that page.

In Findings open **Allowed VLAN mismatch**. DIST-01 Gi0/2 lists 10, 20
and 30, while SW-01 Gi0/1 lists only 10. Check which VLANs should traverse
this path before treating either endpoint as incorrect. **Jump to evidence**
shows the neighbor and trunk records supporting the comparison. Close the
drawer to continue the tour. In Snapshots, compare the two captures
to see what changed on DIST-01. The demo has no earlier SW-01 capture.

In connected mode the guide gives general instructions. Findings use saved
port records, rule outcomes and observation references. Check the original
rule and recommendation for the stored text. Raw command output is not
retained. Treat possible traffic effects as hypotheses.

## Hand off an investigation

Choose **Export report** to preview the engineering report. Download HTML
and open it offline to print or save as PDF. The report includes the job
identity, observed links, limitations, rule details and device evidence
register. The separate JSON option contains the original audit alone.

In an audit of real captures, **Add recorded ping** accepts an existing
authorized measurement. Enter numeric source and destination IPs of the same
family, UTC start time, timeout per request in milliseconds, requests sent
and replies received. A zero reply count is evidence of an unanswered test.
It cannot establish host failure, which trunk the packets used, or the cause
of loss. NULLTRACE does not send ICMP packets. The Arcade Lab illustration
uses synthetic addresses and five unanswered requests.

When available, select a stored discovery job at the same site to include
its management TCP checks. Check the port, target and timestamp against the
incident. These tests may use a different path. A failed TCP attempt does
not identify whether the cause was filtering, refusal or timeout.

Attached checks are included only in the downloaded dashboard HTML. Closing
the preview clears the selection and entered counts. The original database
audit, JSON and server-generated HTML remain independent of the attachments.
Protect the downloaded files like the source observations.

## Compare captures

Open **Snapshots**, choose the device and select **Before** and **After**
in UTC. Choose **Compare**, then **Download comparison** for a standalone
copy. The server compares compatible captures for that device. Review the
interface mode, native VLAN, allowed lists and source lines together.
Newly observed ports are counted separately from membership changes on
existing ports. A record disappearing from the capture cannot establish
physical removal. The selected audit can supply peer context when a confirmed
link and matching local observation are present. An unmatched peer stays unknown.

## Setup

Use Node 24.12.0 and npm 11.6.2 as tested here. The initial install needs the
registry or a populated npm cache. From the project root run the following.

```text
npm --prefix web ci --no-audit --no-fund
npm --prefix web run test:ci
npm --prefix web run build
npm --prefix web run demo
```

In Windows PowerShell use npm.cmd if script execution is disabled. Demo opens a
loopback Vite preview at /?demo=1. Stop it with Ctrl+C. No database, API token,
device or network access is needed to use the synthetic scenario. Switch to
Empty Lab to check missing evidence. Demo exports HTML and JSON.

## Using the blue display

On the connection screen or Overview, use the arrows to switch between the
gyroscope, trefoil and wave field. Move the pointer over the characters to
leave a fading trace. The center button pauses motion and pointer effects.
Reduced motion starts paused. You can still switch forms while paused.
The artwork is decorative and independent of network activity.

In Observed topology, hover over a device or focus it with Tab to highlight
its links. Press Enter to inspect its evidence. The legend describes neighbor
observations. A confirmed link alone cannot establish traffic delivery.

## Connect to stored data

After building the web assets, run these from the project root.

```text
go test -tags dashboard -count=1 -run TestEmbeddedDashboard ./internal/api
go build -trimpath -tags dashboard -o bin/nulltrace ./cmd/nulltrace
```

Use bin/nulltrace.exe on Windows. Follow [local API setup](API.md) for the
migrated database and application role. For the public source, run
`serve --listen 127.0.0.1:8080` and connect with the token supplied at startup.

**Desktop preview.** In builds with automatic sign-in, use
`serve --open --listen 127.0.0.1:8080`. Use the signed-in tab it opens.
Disconnect clears the displayed data. Click Connect in the same tab to
return without entering a token. Automatic sessions support refresh even
while disconnected. Choose Sign out to remove reconnect access. Manual
connections require an operator token initially and clear on reload.
The Vite preview serves only the demo. Treat exported reports as sensitive files. Bundled license texts
are available at /assets/licenses.txt.

- Overview combines current inventory with observed links and rule counts
  from the latest available completed or partial report. Check the job time,
  source and limitations. Missing checks show a dash. A completed job can fail
  rules. Synthetic history remains labeled even in the connected application.
- Inventory searches saved entries and shows stored discovery checks. Add
  authorized addresses manually as unverified devices. Use the existing
  [discovery workflow](DISCOVERY.md) for approved probe/collection jobs and
  profile verification.
- Jobs opens earlier investigations, shows active status and supports requesting
  cancellation. Run audit rechecks an existing source without making device
  connections. IF-001 and IF-002 operator case files still use the
  [incident CLI](INCIDENTS.md). The existing API has no incident case route.
- Topology shows known nodes and observed adjacency. Large graphs, long names
  and unresolved endpoints use a list. An absent link cannot prove disconnection.
  Open a node or select a link in Topology to inspect the evidence.
- Findings filters outcomes and opens a drawer with observation IDs, lines
  and recommendations. Use Tab and Enter to open controls and Escape to close.
  Snapshots compares two captures through the server. Capture times cannot
  establish change time or causation.
- Catalog loading stops with an error at 100 full pages of 100 records per
  resource. Requests time out after 15 seconds. Active jobs refresh every
  2.5 seconds. Refresh manually for work started by another client.

## Rendering and accessibility

Overview and snapshot counters use locally bundled Oxanium SemiBold with
equal-width digits. A short pattern of glowing segments appears when a
numeric reading mounts or changes. The displayed value is always the actual
result. Missing readings retain a dash. Reduced motion skips the effect.

The electric-blue instrument uses local fonts and the variables in
`web/src/style.module.css`. The application shell and report views use DOM
text. Topology uses SVG with keyboard-selectable devices and an endpoint list
for cases that cannot be drawn reliably. Diagnostic status is labeled in text.

`Scene.tsx` controls visibility, reduced motion, playback and cleanup.
`ascii.ts` projects procedural surfaces into a bounded 260 × 72 character
grid. A cached glyph atlas, ordered dither and decaying light buffer create
the phosphor effect. The pointer changes that light buffer only. The renderer
uses Canvas 2D, reads no network observations and stops scheduling frames
when paused, hidden or outside the viewport. The decorative canvas is hidden
from assistive technology. Report exports do not include it.

## Browser verification

After the production build set CHROME_PATH to a local Chromium-compatible
executable and run `npm --prefix web run test:browser`. This uses
playwright-core with a temporary loopback preview and synthetic responses.
The tagged Go test independently fetches the real embedded assets over
loopback and verifies policy and API isolation. Repeat it on native Linux.
Normal untagged Go builds remain independent of npm and web/dist.
