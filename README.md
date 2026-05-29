# UNA Package Manager
> **© 2026 Altha36. Licensed under the GNU General Public License v3 (GPL-3.0-or-later).**

### ⚠️ Trademark Notice
The names **UNA**, **Altha36**, **GatiHost**, and **UincOS** are trademarks belonging to the project creator. While the source code is free and open under the GPLv3, you **cannot** use these names or logos in modified versions or forks distributed to third parties without explicit permission. Modified versions must be clearly rebranded under a different name.

![Altha36](https://img.shields.io/badge/Altha36-Project-feca74?style=for-the-badge&labelColor=202020)
![GPL-3.0](https://img.shields.io/badge/License-GPL_v3-feca74?style=for-the-badge&labelColor=202020)
![UNA](https://img.shields.io/badge/UNA-007bff?style=for-the-badge&labelColor=202020)
![Go Version](https://img.shields.io/badge/go-1.24+-blue?style=for-the-badge&logo=go)

🌐 *Leia isso em [Português Brasileiro](README-BR.md).*

---

### LICENSE & POLICIES

> This project is licensed under the **Altha Source License v2.0 (ASL-2.0)**. While the source code is available for auditing, personal builds, and non-competing commercial use, **commercial competition is strictly restricted** within specific niches (such as paid repositories or commercial OS integration).
>
> Please refer to the [**NOTICE.txt**](NOTICE.txt) file for the full designation of the **Primary Service** and prohibited commercial scopes. Unauthorized commercial redistribution or competitive forking is a violation of the license terms.

---

**UNA** is a next-generation, high-performance package manager built from the ground up in Go. Developed as the core of the **Altha36** ecosystem and **UincOS**, UNA bridges the gap between the simplicity and the bleeding-edge speed of Arch.

It is designed to be **atomic, isolated, and incredibly fast**, ensuring that your system stays clean while your applications run with native performance.

---

## Key Features

### ⚡ Arch-Speed Stream Extraction
Unlike traditional managers that download, save, and then extract, UNA uses a **Stream-Based Engine**. Using `io.TeeReader`, it hashes and extracts packages in a single pass, directly from the network to the disk, maximizing I/O efficiency.

### Atomic Security & Integrity
* **Atomic Move:** Installations are staged in a "shadow" directory. The application only becomes official once the integrity is verified and a final `os.Rename` is executed.
* **SHA-256 Validation:** Every byte is checked against a repository-provided hash to prevent corruption or tampering.
* **Write-Locking:** A specialized locking mechanism (`/tmp/una.lock`) who prevents concurrent write operations, protecting your metadata from corruption.

### Superior Dependency Management
UNA solves the "Dependency Hell" without the bloat of Flatpaks or Snaps:
* **LD_LIBRARY_PATH Isolation:** Each app carries its own required libraries in a dedicated folder, injected at runtime.
* **System Integration:** Automatically links binaries to `/usr/local/bin` and generates `.desktop` entries for your application menu.

## Setup & Compilation

*Note: UNA is currently in active development. Use at your own risk.*

```bash
# Prerequisites
# To compile UNA, you will need Go and Make installed on your system.

# 1. Prepare the environment directories and default sources
sudo mkdir -p /opt/una /etc/una
echo '[
  {
    "url": "https://raw.githubusercontent.com/UincOS/Packages/",
    "branch": "stable"
  }
]' | sudo tee /etc/una/sources.json > /dev/null
```

```bash
# 2. Clone the repository
git clone https://github.com/UincOS/UNA.git
cd UNA
```

```bash
# 3. Build the binary
make una
```

### Installing

```bash
# Installs una to local system path with execution permissions
sudo install -m 755 dist/una /usr/local/bin/
```
```bash
# Installs una to global system path with execution permissions
sudo install -m 755 dist/una /usr/bin/
```