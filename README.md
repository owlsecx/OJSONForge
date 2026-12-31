<h1 align="center">🦉 OJSONForge</h1>

<p align="center"><b>JSON · Query, Transform, Validate & Pretty</b><br/>
pretty · minify · query · stats · diff · flatten · schema · jsonl</p>

<p align="center">
  <img src="https://img.shields.io/badge/Platform-Linux-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Category-OCore-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/License-GPL--3.0--only-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Go-1.22%2B-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/OwlSec-Toolkit-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Version-2.0.0-0a0a0a?style=flat-square&labelColor=b30000"/>
</p>

<p align="center">
  <a href="https://github.com/owlsecx/OJSONForge/releases/tag/v2.0.0"><b>⬇️ Download v2.0.0</b></a> ·
  <a href="https://owlsec.org"><b>owlsec.org</b></a>
</p>

---

> ⚠️ **AUTHORISED USE ONLY** — Process only JSON you own or have authorisation to handle. Unauthorised use is illegal.

---

## 📌 Overview

> 🔓 **OJSONForge is fully open source.** The complete source code is published in
> this repository under the GNU GPL-3.0. Nothing is hidden: read it, build it, audit it.

OJSONForge is an offline json · query, transform, validate & pretty written in Go. jq is great until you need a structural diff, a schema guess, JSONL repair and a pretty colour print in one static binary with no dependencies. I wrote OJSONForge so every JSON chore on an engagement lives in one place. Reports export as txt, Markdown, JSON, CSV or SARIF where applicable, and everything runs as one static binary with no third-party modules.

---

## 💭 Why I built this

jq is great until you need a structural diff, a schema guess, JSONL repair and a pretty colour print in one static binary with no dependencies. I wrote OJSONForge so every JSON chore on an engagement lives in one place.

— Khaled.s.Haddad

---

## ✨ Features

- **Pretty / minify / validate** JSON and JSONL
- **Query**, structure stats, flatten / unflatten
- **Structural diff** and schema inference
- File, stdin or inline input; colour output
- Interactive menu, demo and self-test
- Standard library only — one static binary, fully offline
- **Nothing gets lost** — long numbers keep every digit, `--pretty` keeps the order of the keys
- **Repeated keys** and anything that follows the document are reported by `--validate`

---

## ⚙️ Requirements

- **Linux**
- From source: Go 1.22 or newer (standard library only)

---

## 📥 Install / Download

**Prebuilt Linux x86-64 binary** — download `OJSONForge` from the
[v2.0.0 release](https://github.com/owlsecx/OJSONForge/releases/tag/v2.0.0):

```bash
chmod +x OJSONForge
./OJSONForge
```

**From source:**

```bash
git clone https://github.com/owlsecx/OJSONForge.git
cd OJSONForge
go build -o OJSONForge .
./OJSONForge
# or install it into your Go bin directory:
go install github.com/owlsecx/OJSONForge@latest
```

---

## 🚀 Usage

```bash
# pretty-print
OJSONForge --pretty data.json

# minify
OJSONForge --minify data.json

# structural diff
OJSONForge --diff a.json b.json

# flatten / schema / JSONL
OJSONForge --flatten data.json
OJSONForge --schema data.json
OJSONForge --jsonl events.jsonl --validate
```

Run `OJSONForge` with no flags for the interactive menu. `--help` lists every flag.

---

## 🗂️ Project layout

```
main.go       modes dispatch, I/O (file / stdin / inline) and the demo
ui.go         colours, banner, prompts and tables
json.go       parse, validate, navigate, colour-print and structure stats
diff.go       structural JSON diff
transform.go  flatten / unflatten / schema inference / JSONL
ops.go        the per-mode handlers
tui.go        interactive menu
help.go       in-app help pages
selftest.go   self-tests
decode.go    decoding without loss, repeated keys
```

---

## 🔍 Transparency

OJSONForge is fully open source: the complete code is in this repository, so you can
read exactly what it does. **No telemetry, no analytics, no licence check-in.**
It uses only the Go standard library. Verify it yourself — read the source.

Release signing, GPL compliance and vulnerability reporting:
[**TRUST.md**](https://github.com/owlsecx/owl-os/blob/main/TRUST.md)

---

## 🤝 Feedback and security

Report suspected vulnerabilities privately to **team@owlsec.org**. See the [security policy](https://github.com/owlsecx/owl-os/blob/main/SECURITY.md).

For non-security bugs and suggestions, [open an issue](https://github.com/owlsecx/OJSONForge/issues). Pull requests are welcome.

---

## 📦 Part of OwlSec Toolkit

This tool is part of the [OwlSec collection](https://github.com/owlsecx/owl-os#tools) of 313 open-source tools. [Owl OS 1.0 Security Core](https://owlsec.org) includes 275+ original tools and 100+ industry-standard tools.

🔗 [owlsec.org](https://owlsec.org)

---

## ©️ License

© 2026 Khaled.s.Haddad / Owlsec LLC

Released under the [GNU General Public License v3.0 only](LICENSE) (SPDX: `GPL-3.0-only`).
