<div align="center">

<img src="assets/gosilver.png" alt="Gosilver logo" width="360">

# Gosilver

**An embedded key-value database written in Go.**

![Go Version](https://img.shields.io/badge/go-1.26-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-blue)

</div>

---

## ✨ Key Features

- 📝 **Write-Ahead Log (WAL)** – rebuilds the memtable and performs crash recovery.
- 🌳 **Memtable** – an in-memory Red-Black Tree so clients can query data efficiently.
- 💾 **SSTables** – built from the memtable once its size threshold is passed.

## 📄 License

Distributed under the MIT License. See [`LICENSE`](LICENSE) for details.
