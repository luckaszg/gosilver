package main

import (
	"encoding/binary"
	"fmt"
	"gosilver/wal"
	"hash/crc32"
	"log"
	"os"

	"github.com/luckaszg/gorithms/tree"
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

func (db GoSilverDB) write(mt *tree.RBTree, key string, value string) (error) {
	// write to WAL
	// TODO: Keep a pointer to file instead of opening and closing it every time
	f, err := os.OpenFile(db.path + "gs.wal", os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)

	if err != nil {
		return fmt.Errorf("failed to open WAL file: %w", err)
	}

	defer f.Close()

	buf := []byte{byte(wal.OpWrite)}
	buf = binary.AppendUvarint(buf, uint64(len(key)))
	buf = append(buf, []byte(key)...)
	buf = binary.AppendUvarint(buf, uint64(len(value)))
	buf = append(buf, []byte(value)...)

	sumcrc32 := crc32.ChecksumIEEE(buf)
	buf = binary.LittleEndian.AppendUint32(buf, sumcrc32)

	_, err = f.Write(buf)

	if err != nil {
		return fmt.Errorf("failed to write to WAL file: %w", err)
	}

	if err := f.Sync(); err != nil {
		return fmt.Errorf("failed to sync WAL file: %w", err)
	}

	// if flush successful, write to memtable afterwards
	mt.Insert([]byte(key), []byte(value))

	return nil
}

func (gs GoSilverDB) read(mt *tree.RBTree, key string) ([]byte, error) {
	// search in memtable first
	node := tree.BST(mt.Root, []byte(key))

	if node != nil {
		return node.V, nil
	}
	
	// search in SSTable if not found in memtable
	// TODO: To be implemented

	return nil, fmt.Errorf("Error while reading from WAL file: key not found")
}

func main() {
	db, err := GoSilver("userdata")
	if err != nil {
		log.Fatal(err)
	}
	_ = db

	// initialize the memtable as red-black tree
	memtable := &tree.RBTree{}

	// write op
	_, err = db.write(memtable, "amazon", "asdf12345")
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.write(memtable, "netflix", "jklrrt")
	if err != nil {
		log.Fatal(err)
	}

	// read op
	value, err := db.read(memtable, "amazon")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(value))

	value, err = db.read(memtable, "netflix")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(value))
}
