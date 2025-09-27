package main

import "fmt"

// todo intercept interrupt signals

func foo(buffer []byte) {
	protocol := []byte("SSH-2.0-OpenSSH_7.2p2 Ubuntu-4ubuntu2.1\r\n")
	for i := 0; i < len(protocol) && i < len(buffer); i++ {
		buffer[i] = protocol[i]
	}
}

func runTrassh() {
	srv := NewServer(":3001")
	go srv.logMessages()
	go srv.ShutDownWithSignals()
	crashIfErr(srv.Start())
}

func main() {
	buffer := []byte{1, 2, 3, 4, 5, 6}
	payloadEndIdx := len(buffer) - 2
	fmt.Println(buffer[:payloadEndIdx])
	// fmt.Println(binary.LittleEndian.Uint32(buffer))
	// fmt.Println(binary.BigEndian.Uint32(buffer))
	// runTrassh()
	//uenvuuuTEST
	// fuuerruuuuosuOpenuuaauu
	// fmtuPrintlnufu
	// fmtuPrintlnuerruErroruuu
	// clientuuuuuClientuu
	// erruuuuclientureadCRLFuu
	// crashIfErruerru
	//ufmtuPrintlnuclientu
	//ufmt.Println(string(buffer))
}
