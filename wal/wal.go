package wal

type Operation byte

const (
	OpNone		Operation = 0b00
	OpRead		Operation = 0b01
	OpWrite 	Operation = 0b10
	OpDelete	Operation = 0b11
)
