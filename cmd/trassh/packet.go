package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
)

const (
	MAX_PACKET_SIZE = 35_000
	HEADER_SIZE     = 5
)

var (
	ErrNotEnoughBytesForPacketHeader  = fmt.Errorf("not enough bytes for packet header")
	ErrNotEnoughBytesForPayload       = fmt.Errorf("not enough bytes for payload")
	ErrNotEnoughBytesForRandomPadding = fmt.Errorf("not enough bytes for random padding")
	ErrMaxPacketSizeExceeded          = fmt.Errorf("client tried to sent a packet bigger than MAX_PACKET_SIZE (%d)", MAX_PACKET_SIZE)
)

// important! this is in network byte order
type Packet struct {
	// denotes the packet lenght but not including the mac addr nor the PacketLength itself
	PacketLength uint32

	// value from 4-255 for making the entire packet of one specific
	// size (for better performance at encrypt/decrypt stuff)
	// while also obfuscating the packet
	PaddingLength byte

	// the actual data from the packet
	Payload []byte

	// the extra random padding we are adding
	RandomPadding []byte

	// the mac address of the package
	Mac []byte
}

func ReadPacket(socket net.Conn) (*Packet, error) {
	// TODO: get the block size based on the ClientToServer cipher
	blockSize := 8 // TODO: this should be 5 not?

	buffer := make([]byte, blockSize)
	n, err := socket.Read(buffer)

	if err != nil {
		return nil, err
	}

	if n < blockSize {
		return nil, ErrNotEnoughBytesForPacketHeader
	}

	var packetLength uint32
	var paddingLength byte

	// TODO: decrypt the block using the ClientToServer cipher
	r := bytes.NewReader(buffer)

	packetLengthBytes := make([]byte, 4)
	_, err = r.Read(packetLengthBytes)

	if err != nil {
		return nil, err
	}

	packetLength = binary.BigEndian.Uint32(packetLengthBytes)

	if packetLength > MAX_PACKET_SIZE {
		return nil, ErrMaxPacketSizeExceeded
	}

	paddingLength, err = r.ReadByte()

	if err != nil {
		return nil, err
	}

	// n1 := packetLength - paddingLength - 1
	// bytesToRead := packetLength - uint32(blockSize) + 4
	// TODO: what the fuck is this
	bytesToRead := packetLength - uint32(blockSize) + 4
	// bytesToRead := packetLength - uint32(paddingLength)
	// why it isn't like this
	restOfPacket := make([]byte, bytesToRead)
	n, err = socket.Read(restOfPacket)

	if err != nil {
		return nil, err
	}

	if n < int(bytesToRead) {
		return nil, ErrNotEnoughBytesForPayload
	}

	payloadEndIdx := packetLength - uint32(paddingLength)
	// [
	// DDDDDPPPP
	// 9-4
	// 5
	// ]
	payload := restOfPacket[:payloadEndIdx]

	paddingIdx := payloadEndIdx + 1
	randomPadding := restOfPacket[paddingIdx : paddingIdx+uint32(paddingLength)]
	n, err = socket.Read(randomPadding)

	if err != nil {
		return nil, err
	}

	if n < int(paddingLength) {
		return nil, ErrNotEnoughBytesForRandomPadding
	}

	return &Packet{
		PacketLength:  packetLength,
		PaddingLength: paddingLength,
		Payload:       payload,
		RandomPadding: randomPadding,
	}, nil
}
