# Supported evidence and device limitations

Phase 5 retains the native VLAN from supported trunk rows. Interface intent,
admin/oper state and ingress counters come from explicitly labeled case files.
The SSH adapter has no new commands. Incident evidence is limited to the
selected device, operator-mapped port and any matching stored observations.

**No physical device/model/firmware is verified or supported for live use yet.**
The Cisco IOS-style parser profile, `ciscoios-offline-v1`, is tested with synthetic
fixtures and a controlled local SSH server. Phase 2 adds experimental SSH collection;
Phase 4 adds bounded TCP discovery and CDP topology with explicit inventory-name
mapping. SNMP and LLDP remain unimplemented; hardware compatibility and native
Linux LAN validation remain pending. A reachable port never approves a vendor.
A working parser fixture is not evidence
that a particular switch is supported.

## Accepted offline profile

Input is command payload without prompts, command echo, pagination or terminal
escape sequences. LF/CRLF and horizontal whitespace are accepted. UTF-8 must be
valid. Command output is limited to 64 KiB, lines to 8 KiB and each table to 128
rows. Unsupported data is rejected atomically, retaining observation metadata and
a safe reason without exposing raw output. Partial/truncated source metadata is
never upgraded to complete merely because the text looks parseable.

`show interfaces trunk` requires four tables, in this order:

1. Port / mode / encapsulation / status / native VLAN.
2. VLANs allowed on trunk.
3. VLANs allowed and active in management domain.
4. VLANs in spanning-tree forwarding state and not pruned.

All tables must identify the same ports exactly once. Supported mode tokens are
`on`, `auto`, `desirable`; encapsulation is `802.1q` or `n-802.1q`; status must be
`trunking`; native VLAN must be numeric in 1..4094. Native/active/forwarding values
are syntax checked but not audited by VLAN-001. Only the allowed set enters its
normalized interface value. Unknown table layouts or state tokens fail closed.

VLAN values support explicit integers in 1..4094, comma-separated members and
inclusive ascending ranges, `all` (1..4094) and `none` (known empty). Sets are sorted
and deduplicated. At most 256 comma-separated segments are accepted. No missing
value implies a default, and running-config `add`, `remove`, `except`, wrapped
lists and arbitrary configuration commands are unsupported.

`show cdp neighbors` accepts a header-first summary with single-line neighbor
rows, numeric positive holdtime, recognized single-letter capability flags,
one platform token, and a required matching `Total cdp entries displayed : N`
footer. A complete zero-row result is valid. Wrapped names/rows, capability-code
preambles, extra banners, detail output, unknown headers, duplicate rows and
missing/inconsistent totals are rejected. These strict requirements deliberately
leave many real output variants unsupported until captured in authorized tests.

Supported interface aliases normalize to `GigabitEthernet`, `FastEthernet`,
`TenGigabitEthernet` and `Port-channel`. Physical names have two or three numeric
components; port channels have one positive component. Common Gi/Gig, Fa/Fas,
Te/Ten, Po abbreviations and CDP's separated prefix/number are accepted. Subinterfaces,
other interface families, wrapped columns and physical/member-to-port-channel
mapping are not inferred.

Neighbor device names must exactly match a unique explicit inventory name. There
is no DNS lookup, suffix stripping, hostname-to-management-address inference or
neighbor-driven inventory expansion. Reciprocal endpoint observations are required
for confirmation; competing endpoint claims are conflicting. Timestamps and source
direction are retained, but stale/mixed real collection reconciliation is deferred
until the live collection model exists.

## Provenance and official references

All demo timestamps are fixed synthetic metadata. Normalized observations record
device ID, command, parser version, fixture filename, completeness and timestamp;
interface/neighbor values point to original fixture line numbers. Reports contain
normalized evidence, not raw CLI/configuration text.

The profile was checked against the command/table concepts in Cisco's
[EtherSwitch interface guide](https://www.cisco.com/c/en/us/td/docs/routers/access/interfaces/software/feature/guide/geshwic_cfg.html)
and [IOS CDP command reference](https://www.cisco.com/c/en/us/td/docs/ios-xml/ios/cdp/command/cdp-cr-book/cdp-cr-a1.html).
Fixtures use invented identities and values and do not copy a real deployment.
These references establish command concepts, not tested model/version support.
