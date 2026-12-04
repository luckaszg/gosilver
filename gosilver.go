package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"gosilver/wal"
	"hash/crc32"
	"log"
	"os"

	"github.com/google/uuid"
	"github.com/luckaszg/gorithms/tree"
	"github.com/vmihailenco/msgpack/v5"
)

type JSON map[string]any

type GoSilverDB struct {
	path string
}

func GoSilver(fileName string) (*GoSilverDB, error) {
	if err := os.MkdirAll("db", 0750); err != nil {
		return nil, err
	}

	return &GoSilverDB{path: "db/"}, nil
}

func (db GoSilverDB) write(mt *tree.RBTree, value []byte) (int, error) {
	// write to WAL
	// TODO: Keep a pointer to file instead of opening and closing it every time
	f, err := os.OpenFile(db.path + "gs.wal", os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)

	if err != nil {
		return 0, fmt.Errorf("failed to open WAL file: %w", err)
	}

	defer f.Close()

	key, err := uuid.NewV7()
	if err != nil {
		return 0, fmt.Errorf("failed to generate UUID: %w", err)
	}

	buf := []byte{byte(wal.OpWrite)}
	buf = binary.AppendUvarint(buf, uint64(len(key)))
	buf = append(buf, key[:]...)
	buf = binary.AppendUvarint(buf, uint64(len(value)))
	buf = append(buf, value...)
	
	sumcrc32 := crc32.ChecksumIEEE(buf)
	buf = binary.LittleEndian.AppendUint32(buf, sumcrc32)

	wn, err := f.Write(buf)

	if err != nil {
		return 0, err
	}

	if err := f.Sync(); err != nil {
		return 0, fmt.Errorf("failed to sync WAL file: %w", err)
	}

	// if flush successful, write to memtable afterwards
	mt.Insert(key[:], value)

	return wn, nil
}

func (gs GoSilverDB) read(mt *tree.RBTree, key string) (JSON, error) {
	// node := tree.BST(tree, key)
	mt.Print()
	return nil, errors.New("not implemented yet")
}

func main() {
	db, err := GoSilver("userdata")
	if err != nil {
		log.Fatal(err)
	}
	_ = db

	// initialize the memtable as red-black tree
	memtable := &tree.RBTree{}

	// Create table and return
	// db.createTable("user")
	// db.createTable("market")
	// db.createTable("client")

	// Get table
	//table = db.getTable("users")

	// Write opperation
	// lucasGuerreroData := map[string]any{"name": "Lucas Guerrero", "year_joined": 2026, "title": "software engineer"}
	// nelsonRojasData := map[string]any{"name": "Nelson Rojas", "year_joined": 2025, "title": "senior software engineer"}
	// db.write("user", lucasGuerreroData)
	// db.write("user", nelsonRojasData)

	// nvidiaMarket := map[string]any{"name": "NVIDIA Corporation", "symbol": "NVDA", "active": true}
	// anthropicMarket := map[string]any{"name": "Anthropic", "symbol": "ANT", "active": true}
	lehmanBrothersMarket := map[string]any{"name": "Lehman Brothers", "symbol": "LEHM", "active": false}
	// db.write("market", nvidiaMarket)
	// db.write("market", anthropicMarket)
	// db.write("market", lehmanBrothersMarket)

	jsonc, err := msgpack.Marshal(&lehmanBrothersMarket)
	if err != nil {
		log.Fatal("Error while marshaling data to MessagePack", err)
	}
	db.write(memtable, jsonc)

	// Read opperation (by key)
	nvidia, err := db.read(memtable, "01a20fb0-6e11-72a7-b46f-189b7aeec495")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(nvidia["name"])

	lucas, err := db.read(memtable, "01a20fb0-6e10-7cd7-a93d-900d79001a06")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(lucas["name"])

	// fmt.Print(db.path)
}
