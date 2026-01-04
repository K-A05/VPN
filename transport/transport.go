package transport

import (
	"fmt"
	"context"
	"net"
	"time"
)

type Transport struct{
	conn *net.UDPConn
}

func NewUDPTransport(localAddr, remoteAddr string) (*Transport, error){
	laddr, err := net.ResolveUDPAddr("udp", localAddr)
	if err != nil{
		return nil, fmt.Errorf("resolve local address: %v", err)
	}
	raddr, err := net.ResolveUDPAddr("udp", remoteAddr)
	if err != nil{
		return nil, fmt.Errorf("resolve remote addr: %v", err)
	}

	conn, err := net.DialUDP("udp", laddr, raddr)
	if err != nil{
		return nil, fmt.Errorf("DialUDP: %v", err)
	}

	return &Transport{conn: conn}, nil
}

func (t *Transport) ReadLoop(ctx context.Context, out chan <-[]byte){
	buf := make([]byte, 65535)
	for{
		select{
		case <- ctx.Done():
			return
		default:
			t.conn.SetReadDeadline(time.Now().Add(2 * time.Second))
			n, _, err := t.conn.ReadFromUDP(buf)
			if err != nil{
				continue
			}
			packet := make([]byte, n)
			copy(packet, buf[:n])
			out <- packet
		}
	}
}

func (t *Transport) WriteLoop(ctx context.Context, in <- chan []byte){
	for{
		select{
		case <- ctx.Done():
			return
		case packet := <-in:
			_, err := t.conn.Write(packet)
			if err != nil{
				continue
			}
		}
	}
}
