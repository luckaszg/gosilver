<div align="center">

<img src="assets/gosilver.png" alt="Gosilver logo" width="360">

# Gosilver

**An embedded key-value database written in Go.**

![Go Version](https://img.shields.io/badge/go-1.26-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-blue)

</div>

---

> 🚧 **Work in progress:** Gosilver is under active development and not ready for real use yet. Everything below may be incomplete or change.

## ✨ Key Features

- 📝 **Write-Ahead Log (WAL)** – every write is appended and synced to disk before it reaches the memtable.
- ♻️ **Crash recovery** 🚧 *(WIP, not implemented yet)* – rebuilds the memtable from the WAL on startup.
- 🌳 **Memtable** – an in-memory Red-Black Tree so clients can query data efficiently.
- 💾 **SSTables** 🚧 *(WIP, not usable yet)* – built from the memtable once its size threshold is passed.

## 📄 License

Distributed under the MIT License. See [`LICENSE`](LICENSE) for details.
