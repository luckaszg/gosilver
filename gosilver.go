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

	// write op
	_, err = db.write(memtable, []byte("Hello, World!"))
	if err != nil {
		log.Fatal(err)
	}

	// read op
	_, err = db.read(memtable, "some-key")
	if err != nil {
		log.Fatal(err)
	}

}
