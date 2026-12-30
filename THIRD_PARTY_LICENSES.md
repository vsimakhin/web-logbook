# Third-Party Licenses and Notices

Web Logbook is licensed under the [MIT License](LICENSE). This project incorporates and distributes third-party software components and fonts under their respective licenses, summarized below.

---

## 1. Embedded Fonts (SIL Open Font License 1.1)

The following fonts are embedded in the binary and/or frontend bundle:

- **Liberation Sans Narrow** (`internal/pdfexport/font/LiberationSansNarrow-Regular.ttf`, `LiberationSansNarrow-Bold.ttf`)  
  Copyright (c) 2012 Red Hat, Inc. / Liberation Font Authors — https://github.com/liberationfonts/liberation-fonts
- **B612 Mono** (`internal/pdfexport/font/B612Mono-Regular.ttf`)  
  Copyright (c) 2014-2019 Airbus SAS — https://github.com/polarsys/b612
- **Roboto** (`@fontsource/roboto`, bundled in `app/ui/dist`)  
  Copyright 2011 The Roboto Project Authors — https://github.com/googlefonts/roboto-classic

### SIL OPEN FONT LICENSE Version 1.1 - 26 February 2007

```text
PREAMBLE
The goals of the Open Font License (OFL) are to stimulate worldwide
development of collaborative font projects, to support the font creation
efforts of academic and linguistic communities, and to provide a free and
open framework in which fonts may be shared and improved in partnership
with others.

The OFL allows the licensed fonts to be used, studied, modified and
redistributed freely as long as they are not sold by themselves. The
fonts, including any derivative works, can be bundled, embedded,
redistributed and/or sold with any software provided that any reserved
names are not used by derivative works. The fonts and derivatives,
however, cannot be released under any other type of license. The
requirement for fonts to remain under this license does not apply
to any document created using the fonts or their derivatives.

DEFINITIONS
"Font Software" refers to the set of files released by the Copyright
Holder(s) under this license and clearly marked as such. This may
include source files, build scripts and documentation.

"Reserved Font Name" refers to any names specified as such after the
copyright statement(s).

"Original Version" refers to the collection of Font Software components as
distributed by the Copyright Holder(s).

"Modified Version" refers to any derivative made by adding to, deleting,
or substituting -- in part or in whole -- any of the components of the
Original Version, by changing formats or by porting the Font Software to a
new environment.

"Author" refers to any designer, engineer, programmer, technical
writer or other person who contributed to the Font Software.

PERMISSION & CONDITIONS
Permission is hereby granted, free of charge, to any person obtaining
a copy of the Font Software, to use, study, copy, merge, embed, modify,
redistribute, and sell modified and unmodified copies of the Font
Software, subject to the following conditions:

1) Neither the Font Software nor any of its individual components,
in Original or Modified Versions, may be sold by itself.

2) Original or Modified Versions of the Font Software may be bundled,
redistributed and/or sold with any software, provided that each copy
contains the above copyright notice and this license. These can be
included either as stand-alone text files, human-readable headers or
in the appropriate machine-readable metadata fields within text or
binary files as long as those fields can be easily viewed by the user.

3) No Modified Version of the Font Software may use the Reserved Font
Name(s) unless explicit written permission is granted by the corresponding
Copyright Holder. This restriction only applies to the primary font name as
presented to the users.

4) The name(s) of the Copyright Holder(s) or the Author(s) of the Font
Software shall not be used to promote, endorse or advertise any
Modified Version, except to acknowledge the contribution(s) of the
Copyright Holder(s) and the Author(s) or with their explicit written
permission.

5) The Font Software, modified or unmodified, in part or in whole,
must be distributed entirely under this license, and must not be
distributed under any other license. The requirement for fonts to
remain under this license does not apply to any document created
using the Font Software.

TERMINATION
This license becomes null and void if any of the above conditions are
not met.

DISCLAIMER
THE FONT SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO ANY WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT
OF COPYRIGHT, PATENT, TRADEMARK, OR OTHER RIGHT. IN NO EVENT SHALL THE
COPYRIGHT HOLDER BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY,
INCLUDING ANY GENERAL, SPECIAL, INDIRECT, INCIDENTAL, OR CONSEQUENTIAL
DAMAGES, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
FROM, OUT OF THE USE OR INABILITY TO USE THE FONT SOFTWARE OR FROM
OTHER DEALINGS IN THE FONT SOFTWARE.
```

---

## 2. Mozilla Public License 2.0 (MPL-2.0) Dependencies

The following Go modules are licensed under the **Mozilla Public License Version 2.0**. Source code for these components is available at their respective upstream repositories (pinned in `go.mod`):

- `github.com/go-sql-driver/mysql` — https://github.com/go-sql-driver/mysql
- `github.com/hashicorp/go-version` — https://github.com/hashicorp/go-version
- `github.com/hashicorp/golang-lru/v2` — https://github.com/hashicorp/golang-lru

---

## 3. Direct Go Dependencies (`go.mod`)

| Module | License |
|---|---|
| `codeberg.org/go-pdf/fpdf` | MIT |
| `github.com/go-chi/chi/v5` | MIT |
| `github.com/go-chi/cors` | MIT |
| `github.com/go-sql-driver/mysql` | MPL-2.0 |
| `github.com/golang-jwt/jwt/v5` | MIT |
| `github.com/google/uuid` | BSD-3-Clause |
| `github.com/hashicorp/go-version` | MPL-2.0 |
| `github.com/mstephenholl/go-solar` | MIT |
| `github.com/stretchr/testify` | MIT |
| `golang.org/x/crypto` | BSD-3-Clause |
| `modernc.org/sqlite` | BSD-3-Clause (SQLite C source: Public Domain) |

---

## 4. Direct Frontend Dependencies (`app/ui/package.json`)

| Package | License |
|---|---|
| `@dnd-kit/core`, `@dnd-kit/sortable`, `@dnd-kit/utilities` | MIT |
| `@emotion/react`, `@emotion/styled` | MIT |
| `@fontsource/roboto` | OFL-1.1 |
| `@mapbox/togeojson` | BSD-2-Clause |
| `@mui/icons-material`, `@mui/material`, `@mui/x-data-grid`, `@mui/x-date-pickers` | MIT |
| `@tanstack/react-query` | MIT |
| `compare-versions` | MIT |
| `dayjs` | MIT |
| `export-to-csv` | MIT |
| `file-type` | MIT |
| `ol` (OpenLayers) | BSD-2-Clause |
| `papaparse` | MIT |
| `react`, `react-dom` | MIT |
| `react-grid-layout` | MIT |
| `react-router`, `react-router-dom` | MIT |
| `signature_pad` | MIT |

Transitive production npm dependencies are all under permissive licenses (`MIT`, `ISC`, `BSD-2-Clause`, `BSD-3-Clause`, `Apache-2.0`, `0BSD`, `CC0-1.0`, `Zlib`), with `lerc` and `web-worker` under `Apache-2.0`.
