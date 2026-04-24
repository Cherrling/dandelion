package main

import (
	"encoding/binary"
	"errors"
	"io"
	"net"
)

// SOCKS5-style address types
const (
	AddrIPv4   = 0x01
	AddrDomain = 0x03
	AddrIPv6   = 0x04
)

// Message types
const (
	MsgHello = 0x01
	MsgLeave = 0x02
	MsgChat  = 0x03
)

const MaxRelayHops = 5

// Addr is a SOCKS5-style address: type + addr + port.
type Addr struct {
	Type byte
	Host string
	Port uint16
}

func (a Addr) String() string {
	return net.JoinHostPort(a.Host, uint16ToStr(a.Port))
}

// EncodeAddr writes a SOCKS5-style address to w.
func EncodeAddr(w io.Writer, a Addr) error {
	if err := binary.Write(w, binary.BigEndian, a.Type); err != nil {
		return err
	}
	switch a.Type {
	case AddrIPv4:
		ip := net.ParseIP(a.Host).To4()
		if ip == nil {
			return errors.New("invalid IPv4 address")
		}
		if _, err := w.Write(ip); err != nil {
			return err
		}
	case AddrIPv6:
		ip := net.ParseIP(a.Host).To16()
		if ip == nil {
			return errors.New("invalid IPv6 address")
		}
		if _, err := w.Write(ip); err != nil {
			return err
		}
	case AddrDomain:
		if len(a.Host) > 255 {
			return errors.New("domain name too long")
		}
		if _, err := w.Write([]byte{byte(len(a.Host))}); err != nil {
			return err
		}
		if _, err := w.Write([]byte(a.Host)); err != nil {
			return err
		}
	default:
		return errors.New("unknown address type")
	}
	return binary.Write(w, binary.BigEndian, a.Port)
}

// DecodeAddr reads a SOCKS5-style address from r.
func DecodeAddr(r io.Reader) (Addr, error) {
	var addrType byte
	if err := binary.Read(r, binary.BigEndian, &addrType); err != nil {
		return Addr{}, err
	}
	var host string
	switch addrType {
	case AddrIPv4:
		ip := make([]byte, 4)
		if _, err := io.ReadFull(r, ip); err != nil {
			return Addr{}, err
		}
		host = net.IP(ip).String()
	case AddrIPv6:
		ip := make([]byte, 16)
		if _, err := io.ReadFull(r, ip); err != nil {
			return Addr{}, err
		}
		host = net.IP(ip).String()
	case AddrDomain:
		var length byte
		if err := binary.Read(r, binary.BigEndian, &length); err != nil {
			return Addr{}, err
		}
		name := make([]byte, length)
		if _, err := io.ReadFull(r, name); err != nil {
			return Addr{}, err
		}
		host = string(name)
	default:
		return Addr{}, errors.New("unknown address type")
	}
	var port uint16
	if err := binary.Read(r, binary.BigEndian, &port); err != nil {
		return Addr{}, err
	}
	return Addr{Type: addrType, Host: host, Port: port}, nil
}

// AddrSize returns the wire size of a SOCKS5 address.
func AddrSize(a Addr) int {
	switch a.Type {
	case AddrIPv4:
		return 1 + 4 + 2 // type + ip + port
	case AddrIPv6:
		return 1 + 16 + 2
	case AddrDomain:
		return 1 + 1 + len(a.Host) + 2 // type + len + name + port
	}
	return 0
}

// ResolveAddr parses a "host:port" string into an Addr, detecting IP vs domain.
func ResolveAddr(s string) (Addr, error) {
	host, portStr, err := net.SplitHostPort(s)
	if err != nil {
		return Addr{}, err
	}
	port, err := net.LookupPort("udp", portStr)
	if err != nil {
		return Addr{}, err
	}
	ip := net.ParseIP(host)
	if ip != nil {
		if ip.To4() != nil {
			return Addr{Type: AddrIPv4, Host: ip.String(), Port: uint16(port)}, nil
		}
		return Addr{Type: AddrIPv6, Host: ip.String(), Port: uint16(port)}, nil
	}
	return Addr{Type: AddrDomain, Host: host, Port: uint16(port)}, nil
}

// EncodeHello encodes a HELLO message.
func EncodeHello(id uint16, port uint16, peers []Addr) []byte {
	size := 1 + 2 + 2 + 2 // type + id + port + peer_cnt
	for _, p := range peers {
		size += AddrSize(p)
	}
	buf := make([]byte, size)
	off := 0
	buf[off] = MsgHello
	off++
	binary.BigEndian.PutUint16(buf[off:], id)
	off += 2
	binary.BigEndian.PutUint16(buf[off:], port)
	off += 2
	binary.BigEndian.PutUint16(buf[off:], uint16(len(peers)))
	off += 2
	for _, p := range peers {
		n, _ := encodeAddrBytes(buf[off:], p)
		off += n
	}
	return buf
}

// EncodeLeave encodes a LEAVE message.
func EncodeLeave(id uint16) []byte {
	buf := make([]byte, 3)
	buf[0] = MsgLeave
	binary.BigEndian.PutUint16(buf[1:], id)
	return buf
}

// EncodeChat encodes a CHAT message.
// Wire format: type(1) + sender_id(2) + msg_id(2) + hops(1) + content_len(2) + content
func EncodeChat(senderID uint16, msgID uint16, hops byte, content string) []byte {
	size := 1 + 2 + 2 + 1 + 2 + len(content)
	buf := make([]byte, size)
	buf[0] = MsgChat
	binary.BigEndian.PutUint16(buf[1:], senderID)
	binary.BigEndian.PutUint16(buf[3:], msgID)
	buf[5] = hops
	binary.BigEndian.PutUint16(buf[6:], uint16(len(content)))
	copy(buf[8:], content)
	return buf
}

func encodeAddrBytes(buf []byte, a Addr) (int, error) {
	off := 0
	buf[off] = a.Type
	off++
	switch a.Type {
	case AddrIPv4:
		ip := net.ParseIP(a.Host).To4()
		copy(buf[off:], ip)
		off += 4
	case AddrIPv6:
		ip := net.ParseIP(a.Host).To16()
		copy(buf[off:], ip)
		off += 16
	case AddrDomain:
		buf[off] = byte(len(a.Host))
		off++
		copy(buf[off:], a.Host)
		off += len(a.Host)
	}
	binary.BigEndian.PutUint16(buf[off:], a.Port)
	off += 2
	return off, nil
}

func uint16ToStr(p uint16) string {
	buf := make([]byte, 0, 5)
	if p == 0 {
		return "0"
	}
	for p > 0 {
		buf = append([]byte{byte('0' + p%10)}, buf...)
		p /= 10
	}
	return string(buf)
}
