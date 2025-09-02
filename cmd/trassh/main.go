package main

func main() {
	srv := NewServer(":3001")
	go func() {
		// TODO: check how iterating over channels works
		for {
			for msg := range srv.msgCh {
				logInfo("%s: %s", msg.from, string(msg.payload))
			}
		}
	}()
	crashIfErr(srv.Start())
	// fmt.Println(sr);
}
