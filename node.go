package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"math/rand"
	"net"
	"os"
	"os/signal"
	"time"
)

const heartbeatInterval = 5 * time.Second

type Node struct {
	id    uint16
	port  uint16
	conn  *net.UDPConn
	peers *PeerManager
	quit  chan struct{}
}

func NewNode(port uint16) (*Node, error) {
	conn, err := net.ListenUDP("udp", &net.UDPAddr{Port: int(port)})
	if err != nil {
		return nil, fmt.Errorf("listen: %w", err)
	}
	id := uint16(rand.Intn(65536))

	return &Node{
		id:    id,
		port:  port,
		conn:  conn,
		peers: NewPeerManager(),
		quit:  make(chan struct{}),
	}, nil
}

func (n *Node) Run(bootstrap string) {
	if bootstrap != "" {
		addr, err := ResolveAddr(bootstrap)
		if err != nil {
			log.Printf("invalid bootstrap address %q: %v", bootstrap, err)
		} else {
			msg := EncodeHello(n.id, n.port, nil)
			n.sendTo(msg, addr)
		}
	}

	go n.recvLoop()
	go n.heartbeatLoop()
	go n.cleanLoop()
	go n.uiLoop()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	<-sig
	log.Println("shutting down...")

	leave := EncodeLeave(n.id)
	for _, p := range n.peers.All() {
		n.sendTo(leave, p.Addr)
	}
	close(n.quit)
	n.conn.Close()
}

func (n *Node) recvLoop() {
	buf := make([]byte, 2048)
	for {
		select {
		case <-n.quit:
			return
		default:
		}
		n.conn.SetReadDeadline(time.Now().Add(time.Second))
		nr, remote, err := n.conn.ReadFromUDP(buf)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				continue
			}
			continue
		}
		n.handlePacket(buf[:nr], remote)
	}
}

func (n *Node) handlePacket(data []byte, remote *net.UDPAddr) {
	if len(data) < 1 {
		return
	}
	switch data[0] {
	case MsgHello:
		n.handleHello(data, remote)
	case MsgLeave:
		n.handleLeave(data)
	}
}

func (n *Node) handleHello(data []byte, remote *net.UDPAddr) {
	if len(data) < 7 {
		return
	}
	id := binary.BigEndian.Uint16(data[1:3])
	port := binary.BigEndian.Uint16(data[3:5])
	cnt := binary.BigEndian.Uint16(data[5:7])

	senderAddr := addrFromUDP(remote, port)

	if id == n.id {
		return
	}

	n.peers.AddOrUpdate(id, senderAddr)

	r := bytes.NewReader(data[7:])
	for i := uint16(0); i < cnt; i++ {
		addr, err := DecodeAddr(r)
		if err != nil {
			return
		}
		key := addr.String()
		if key != senderAddr.String() && !n.isSelf(addr) {
			n.peers.AddOrUpdate(0, addr)
		}
	}
}

func (n *Node) handleLeave(data []byte) {
	if len(data) < 3 {
		return
	}
	// We can't identify the peer by ID alone since we key by addr.
	// The LEAVE message only carries ID, so we find and remove by ID.
	id := binary.BigEndian.Uint16(data[1:3])
	for _, p := range n.peers.All() {
		if p.ID == id {
			n.peers.RemoveByAddr(p.Addr)
			break
		}
	}
}

func (n *Node) heartbeatLoop() {
	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-n.quit:
			return
		case <-ticker.C:
			peers := n.peers.Addrs()
			msg := EncodeHello(n.id, n.port, peers)
			for _, p := range n.peers.All() {
				n.sendTo(msg, p.Addr)
			}
		}
	}
}

func (n *Node) cleanLoop() {
	ticker := time.NewTicker(cleanInterval)
	defer ticker.Stop()
	for {
		select {
		case <-n.quit:
			return
		case <-ticker.C:
			n.peers.Clean()
		}
	}
}

func (n *Node) uiLoop() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-n.quit:
			return
		case <-ticker.C:
			peers := n.peers.All()
			fmt.Printf("\rPeers: %d ", len(peers))
			for i, p := range peers {
				if i > 4 {
					fmt.Printf("...")
					break
				}
				fmt.Printf("[%04x@%s] ", p.ID, p.Addr.String())
			}
			fmt.Print("  ")
		}
	}
}

func (n *Node) sendTo(data []byte, addr Addr) {
	var udpAddr *net.UDPAddr
	switch addr.Type {
	case AddrIPv4, AddrIPv6:
		udpAddr = &net.UDPAddr{IP: net.ParseIP(addr.Host), Port: int(addr.Port)}
	case AddrDomain:
		resolved, err := net.ResolveUDPAddr("udp", addr.String())
		if err != nil {
			return
		}
		udpAddr = resolved
	}
	if udpAddr == nil {
		return
	}
	n.conn.WriteToUDP(data, udpAddr)
}

func (n *Node) isSelf(addr Addr) bool {
	if addr.Port != n.port {
		return false
	}
	ip := net.ParseIP(addr.Host)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsUnspecified() {
		return true
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return false
	}
	for _, a := range addrs {
		if ipNet, ok := a.(*net.IPNet); ok && ipNet.IP.Equal(ip) {
			return true
		}
	}
	return false
}

func addrFromUDP(addr *net.UDPAddr, port uint16) Addr {
	ip := addr.IP
	if ip4 := ip.To4(); ip4 != nil {
		return Addr{Type: AddrIPv4, Host: ip4.String(), Port: port}
	}
	return Addr{Type: AddrIPv6, Host: ip.String(), Port: port}
}
