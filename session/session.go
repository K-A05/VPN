package session

import (
	"net"
	"time"
)

type Session struct{
	DeviceIP net.IP


  Outbound chan []byte // transport
  Inbound chan []byte // recieve

	LastSeen time.Time
}


