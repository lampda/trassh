package main

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
)

var (
	ErrServerIsClosed = fmt.Errorf("server is closed")
)

const (
	SERVER_PROTOCOL_VERSION_EXCHANGE = "SSH-2.0-SSHServer"
)

type Message struct {
	from    string
	payload []byte
}

type Server struct {
	path   string
	config map[string]any
	// tcp shit
	listenAddr string
	listener   net.Listener
	// quitCh     chan struct{} // <- this makes the channel to no memory (idk what he actually means by this)
	quitCh  chan bool // <- this makes the channel to no memory (idk what he actually means by this)
	msgCh   chan Message
	clients map[string]Client
}

func NewServer(port string) *Server {
	path, err := os.Getwd()
	crashIfErr(err)
	return &Server{
		listenAddr: port,
		path:       path,
		config:     nil,
		quitCh:     make(chan bool),
		// TODO: diff between buffered and unbuffered channels please
		msgCh:   make(chan Message, 16),
		clients: make(map[string]Client),
	}
}

func (s *Server) logMessages() {
	for msg := range s.msgCh {
		log([]string{"#6527F5", msg.from}, "%s", string(msg.payload))
	}
}

func (s *Server) InitClient(conn net.Conn) {
	s.clients[conn.RemoteAddr().String()] = Client{
		ProtocolVersionExchange: "",
		Conn:                    conn,
	}
	conn.Write([]byte(SERVER_PROTOCOL_VERSION_EXCHANGE))
}

func (s *Server) Stop() {
	if s.listener != nil {
		logInfoln("stopping tcp server")
		s.quitCh <- true
		s.listener = nil
	} else {
		logError("tried to stop tcp server while the listener is nil")
	}
}

func (s *Server) ShutDownWithSignals() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	sig := <-quit
	logInfoln("shutting down server by user [SIGNAL]: %s", sig.String())
	s.Stop()
	os.Exit(0)
}

func (s *Server) Poll() {
}

func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.listenAddr)
	if err != nil {
		return err
	}
	logInfo("listening on %s\n", s.listenAddr)
	defer listener.Close()
	s.listener = listener
	go s.acceptLoop()
	// TODO: also this what why quitchannels pattern in golang
	<-s.quitCh
	// we close the message channel so all the connections attached to it just shut down gracefully
	// for _, msg := range s.messages {
	// 	close(msg.payload)
	// }
	return nil
}

func (s *Server) acceptLoop() error {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if <-s.quitCh {
				return ErrServerIsClosed
			}
			continue
		}
		logInfo("new connection: %s\n", conn.RemoteAddr())
		s.InitClient(conn)
		go s.readLoop(conn)
	}
}

func (s *Server) readLoop(conn net.Conn) {
	defer conn.Close()

	buffer := make([]byte, 2048)
	for {
		n, err := conn.Read(buffer)
		// TODO: check for EOF
		if err != nil {
			logErr(err)
			// conn.Close()
			continue
		}
		msg := buffer[:n]
		newMsg := Message{
			from:    conn.RemoteAddr().String(),
			payload: msg,
		}
		if string(msg) == "\r\n" {
			s.Stop()
			return
		}
		s.msgCh <- newMsg
		conn.Write([]byte("received uwu\n"))
	}

}
