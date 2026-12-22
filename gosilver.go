package main

import (
	"encoding/binary"
	"fmt"
	"gosilver/wal"
	"hash/crc32"
	"log"
	"os"
	"unsafe"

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

	// check for memtable size and flush to SSTable if surpassed the threshold of 8MB (could be configurable in the future)
	// if shallow size of memtable is larger than 8MB, flush to SSTable
	memtableSize := unsafe.Sizeof(mt)
	if memtableSize > 8 * (1 << 20) {
		err = SSTableFlush(mt)
		if err != nil {
			// TODO: might need a rollback or retry mechanism here if flush fails
			return fmt.Errorf("Error while flushing to a SSTable: %w", err)
		}
	}

	return nil
}

func (gs GoSilverDB) read(mt *tree.RBTree, key string) ([]byte, error) {
	// search in memtable first
	node := tree.BST(mt.Root, []byte(key))

	if node != nil {
		return node.V, nil
	}
	
	// search in SSTable if not found in memtable
	// TODO(WIP): SSTable reads are not implemented yet

	return nil, fmt.Errorf("Error while reading from WAL file: key not found")
}

// SSTableFlush flushes the memtable to a new SSTable file.
//
// WIP: it only creates the numbered file for now, the memtable contents are not written yet.
func SSTableFlush(mt *tree.RBTree) error {
	// read counter file to get the current SSTable number, if file doesn't exist, create it and set the number to 0
	cf, err := os.OpenFile("/db/sst.counter", os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("counter file couldn't be opened")
	}

	defer cf.Close()

	var currentCounter int64;

	err = binary.Read(cf, binary.LittleEndian, &currentCounter)
	nextCounter := currentCounter + 1

	// create a new SSTable file with the incremented number
	sstf, err := os.OpenFile(fmt.Sprintf("db/gs.sst%d", nextCounter), os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("error while opening or creating SSTable")
	}

	sstf.WriteString("") 

	// replace the counter file with the incremented number
	if err = binary.Write(cf, binary.LittleEndian, nextCounter); err != nil {
		return fmt.Errorf("error while updating counter in counter file")
	}

	return nil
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
	err = db.write(memtable, "amazon", "asdf12345")
	if err != nil {
		log.Fatal(err)
	}

	err = db.write(memtable, "netflix", "jklrrt")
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
