package main

import "net"

type Client struct {
	ProtocolVersionExchange             string   `json:"protocol_version_exchange"`
	HasCompletedProtocolVersionExchange bool     `json:"has_completed_protocol_version_exchange"`
	Conn                                net.Conn `json:"conn"`
}

func (c *Client) readSocket(buffer []byte) (int, error) {
	if env == TEST {
		protocol := []byte("SSH-2.0-OpenuowowuSSH_7.2p2 Ubuntu-4ubuntu2.1\r\n")
		for i := 0; i < len(protocol) && i < len(buffer); i++ {
			buffer[i] = protocol[i]
		}
		return len(buffer), nil
	} else {
		return c.Conn.Read(buffer)
	}
}

func (c *Client) Disconnect() {
	todo("*client.Disconnect")
}

func (c *Client) Send(data []byte) {
	c.Conn.Write(data)
}

func (c *Client) SendString(data string) {
	c.Conn.Write([]byte(data))
}

func (c *Client) readProtocolVersionExchange() error {
	if !c.HasCompletedProtocolVersionExchange {
		err := c.readCRLF()

		if err != nil {
			c.Disconnect()
			return err
		}

		logInfoln("protocolVersionExchange: %s", c.ProtocolVersionExchange)
	}
	return nil
}

func (c *Client) findRN(buffer []byte) (int, bool) {
	foundR := false
	foundN := false

	var n int
	for i, b := range buffer {
		if foundR && b == '\n' {
			foundN = true
			break
		}
		if b == '\r' {
			foundR = true
		} else {
			n = i
		}
	}

	return n, foundR && foundN
}

func (c *Client) readCRLF() error {
	// buffer := make([]byte, 0, 2048)
	buffer := make([]byte, 2048)
	protocolVersion := make([]byte, 0, 2048)
	for {
		n, err := c.readSocket(buffer)
		if err != nil {
			logErr(err)
			return err
		}

		n, ended := c.findRN(buffer)
		protocolVersion = append(protocolVersion, buffer[:n]...)

		if ended {
			break
		}
	}

	c.ProtocolVersionExchange = string(protocolVersion)
	c.HasCompletedProtocolVersionExchange = true

	return nil
}

func (c *Client) Poll() error {

	err := c.readProtocolVersionExchange()

	if err != nil {
		return err
	}

	if c.HasCompletedProtocolVersionExchange {
		todo("read an process packets")
	}

	return nil
}
