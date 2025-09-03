package main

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
	runTrassh()
	// env = TEST
	// f, err := os.Open("aa")
	// fmt.Println(f)
	// fmt.Println(err.Error())
	// client := &Client{}
	// err := client.readCRLF()
	// crashIfErr(err)
	// fmt.Println(client)
	// fmt.Println(string(buffer))
}
