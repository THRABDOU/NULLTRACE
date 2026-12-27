# Third-party notices

The Apache-2.0 grant for original NULLTRACE code does not replace any terms below.
The source tree references modules and packages by version. A dashboard build
embeds the production frontend, including fonts, and serves the full package
license texts at `/assets/licenses.txt`. Keep **THIRD-PARTY.txt**, **LICENSE**,
**NOTICE** and this file with the staged executables. For a different build,
recheck the actual dependency graph and regenerate the notices.

## Go executables

The packaging script queries both target dependency graphs, reads the licenses
from the selected module directories and includes the Go toolchain license.
Sources below link to upstream projects. The exact module checksums are in
[go.sum](go.sum). The [manifest](go.mod) distinguishes direct and indirect modules.

| Component | Version | Terms |
| --- | --- | --- |
| [Go runtime and standard library](https://go.dev/LICENSE) | 1.27.5 | BSD-3-Clause |
| [chi](https://github.com/go-chi/chi) | v5.5.0 | MIT |
| [migrate](https://github.com/golang-migrate/migrate) | v4.20.1 | MIT, including original and modified work notices |
| [pgx](https://github.com/jackc/pgx) | v5.13.0 | MIT |
| [pgerrcode](https://github.com/jackc/pgerrcode) | v0.0.0-20250907135507-afb5586c32a6 | MIT |
| [pgpassfile](https://github.com/jackc/pgpassfile) | v1.0.0 | MIT |
| [pgservicefile](https://github.com/jackc/pgservicefile) | v0.0.0-20240606120523-5a60cdf6a761 | MIT |
| [puddle](https://github.com/jackc/puddle) | v2.2.4 | MIT |
| [x/crypto](https://go.googlesource.com/crypto) | v0.61.0 | BSD-3-Clause |
| [x/sync](https://go.googlesource.com/sync) | v0.25.0 | BSD-3-Clause |
| [x/sys](https://go.googlesource.com/sys) | v0.51.0 | BSD-3-Clause |
| [x/term](https://go.googlesource.com/term) | v0.49.0 | BSD-3-Clause |
| [x/text](https://go.googlesource.com/text) | v0.45.0 | BSD-3-Clause |

Go also ships internal copies of x/crypto, x/net, x/sys and x/text under
the Go Authors' BSD terms. The toolchain lists their revisions in
`src/vendor/modules.txt`. The normal build uses the standard Go toolchain
without BoringCrypto. Neither the compiler nor a PostgreSQL server ships
in the stage.

## Embedded dashboard

| Component | Version | Terms and credit |
| --- | --- | --- |
| [React, React DOM and Scheduler](https://github.com/facebook/react) | 19.3.1, 19.3.1, 0.28.0 | MIT, Meta Platforms, Inc. and affiliates |
| [Lucide React](https://github.com/lucide-icons/lucide) | 1.91.0 | ISC, Lucide Icons and Contributors. The bundled license identifies icons also covered by Cole Bemis's MIT notice. |
| [Space Grotesk](https://github.com/floriankarsten/space-grotesk) via @fontsource-variable/space-grotesk | 5.3.1 | OFL-1.1, Copyright 2020 The Space Grotesk Project Authors |
| [IBM Plex Mono](https://github.com/IBM/plex) via @fontsource/ibm-plex-mono | 5.3.2 | OFL-1.1, Copyright 2017 IBM Corp. |
| [Oxanium](https://github.com/sevmeyer/oxanium) via @fontsource/oxanium, Latin SemiBold (600) | 5.3.1 | OFL-1.1, Copyright 2019 The Oxanium Project Authors |
| [Vite](https://github.com/vitejs/vite) and [Rolldown](https://github.com/rolldown/rolldown) | 8.4.3 and 1.4.0 | MIT, VoidZero and contributors. Notices cover generated preload and module helpers. The build tools themselves are not distributed. |

The [Fontsource](https://github.com/fontsource/fontsource) web font files are
bundled without editing the typefaces. Preserve the font copyright statements
and OFL texts, including any reserved names. Screenshots in docs/examples show
the synthetic demo with these fonts and icons. They are rendered examples,
not additional font or icon packages.

## Rendering and design references

The local Canvas 2D implementation in web/src/ascii.ts uses a character atlas,
ordered dithering, and changed-cell updates informed by
[Taste Skill's ascii-shade](https://github.com/Leonxlnx/taste-skill/blob/952435f63acece7d2fcb4b4d3c1786c1c43603e0/skills/taste-skill/assets/effects/ascii-shade/effect.js).
Its point surfaces, depth and light buffers, form transitions and pointer
persistence are implemented here. The upstream script and fx.js are not shipped.
The [upstream MIT notice](https://github.com/Leonxlnx/taste-skill/blob/952435f63acece7d2fcb4b4d3c1786c1c43603e0/LICENSE)
is reproduced below to cover the reference.

[WebdesignSkills](https://github.com/davidpban/WebdesignSkills/blob/486d63ec16178300fdaa2e5add4dc823a4170c85/LICENSE)
(MIT, 2026 Meng To) and [Impeccable](https://github.com/pbakaus/impeccable/blob/d5d8b7526ed8818e8715ae446ed60dc3d949c900/LICENSE)
(Apache-2.0) informed design and motion review. Their instructions and tools
are not bundled. The signal mark, favicon paths, instrument dial and rack
geometry are inline project artwork. No GSAP, WebGL shaders, Three.js,
external illustration packs or vendor skill runtimes were identified.

## Development tools

[package-lock.json](web/package-lock.json) enumerates npm versions, sources,
integrity and license identifiers including optional platform binaries.
Development tools include TypeScript, React types, Vite, Vitest, Playwright
Core and Prettier. The lock includes Apache-2.0, BSD-3-Clause, ISC, MIT,
MPL-2.0 and OFL-1.1. Lightning CSS and its platform builds are MPL-2.0 build
tools. Do not include node_modules, browser installations, Go module caches,
scanner binaries, local skills, PostgreSQL images or developer tools in a
release. Reassess their separate licenses if distributing them.

## Taste Skill notice

```text
MIT License

Copyright (c) 2026 Leonxlnx

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## Unicode data

Go and x/text include derived character tables. The [Unicode data notice](https://www.unicode.org/license.txt) is included for those tables.

~~~text
UNICODE LICENSE V3

COPYRIGHT AND PERMISSION NOTICE

Copyright © 1991-2026 Unicode, Inc.

NOTICE TO USER: Carefully read the following legal agreement. BY
DOWNLOADING, INSTALLING, COPYING OR OTHERWISE USING DATA FILES, AND/OR
SOFTWARE, YOU UNEQUIVOCALLY ACCEPT, AND AGREE TO BE BOUND BY, ALL OF THE
TERMS AND CONDITIONS OF THIS AGREEMENT. IF YOU DO NOT AGREE, DO NOT
DOWNLOAD, INSTALL, COPY, DISTRIBUTE OR USE THE DATA FILES OR SOFTWARE.

Permission is hereby granted, free of charge, to any person obtaining a
copy of data files and any associated documentation (the "Data Files") or
software and any associated documentation (the "Software") to deal in the
Data Files or Software without restriction, including without limitation
the rights to use, copy, modify, merge, publish, distribute, and/or sell
copies of the Data Files or Software, and to permit persons to whom the
Data Files or Software are furnished to do so, provided that either (a)
this copyright and permission notice appear with all copies of the Data
Files or Software, or (b) this copyright and permission notice appear in
associated Documentation.

THE DATA FILES AND SOFTWARE ARE PROVIDED "AS IS", WITHOUT WARRANTY OF ANY
KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT OF
THIRD PARTY RIGHTS.

IN NO EVENT SHALL THE COPYRIGHT HOLDER OR HOLDERS INCLUDED IN THIS NOTICE
BE LIABLE FOR ANY CLAIM, OR ANY SPECIAL INDIRECT OR CONSEQUENTIAL DAMAGES,
OR ANY DAMAGES WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS,
WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION,
ARISING OUT OF OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THE DATA
FILES OR SOFTWARE.

Except as contained in this notice, the name of a copyright holder shall
not be used in advertising or otherwise to promote the sale, use or other
dealings in these Data Files or Software without prior written
authorization of the copyright holder.
~~~

## GNS3 project layouts

The demo includes topology extracts with normalized IDs and display names.
Appliance data, configurations and executable content are excluded.

### justintihno/CCNA-200-301-GNS3-Labs

- [VLAN and trunking](https://github.com/justintihno/CCNA-200-301-GNS3-Labs/blob/9c879f62bc880271fe1203c7445fdf0dd71dfd18/0x00-VLAN_and_Trunking/0x00-VLAN_and_Trunking.gns3)
- [Router on a stick](https://github.com/justintihno/CCNA-200-301-GNS3-Labs/blob/9c879f62bc880271fe1203c7445fdf0dd71dfd18/0x01-Router_on_a_stick/0x01-ROAS.gns3)

MIT License

Copyright (c) 2026 Justin Tihno

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

### Natnael-Dev/gns3-network-lab-simulations

- [Wired LAN](https://github.com/Natnael-Dev/gns3-network-lab-simulations/blob/470e483c3583c848aba3057bf2927a6325fa265b/projects/Week1_Wired_LAN/Week1_Wired_LAN.gns3)

MIT License

Copyright (c) 2026

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

### cismembrane/gns3-labs

- [Redundant OSPF and HSRP](https://github.com/cismembrane/gns3-labs/blob/018200fa8ebbb7b6069d1e58e6f223826afa0c60/redundant-ospf-hsrp-eem-dhcp/redundant-ospf-hsrp-eem-dhcp.gns3)

MIT License

Copyright (c) 2026 cismembrane@gmail.com

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

## Team View QR codes

qrcode.react 4.2.0 includes the following component.

QR Code generator library (TypeScript)

Copyright (c) Project Nayuki.
https://www.nayuki.io/page/qr-code-generator-library

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
