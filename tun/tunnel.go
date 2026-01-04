package tun

import(
	"context"
	"syscall"
	"os"
	"unsafe"
	"fmt"
)

type Interface struct{
	File *os.File
	Name string
}

func NewInterface(name, ip string, mtu int) (*Interface, error){
	file, err := os.OpenFile("/dev/net/tun", os.O_RDWR, 0) // Google: /dev/net/tun is a special linux character device file that acts as an end point for creating virtual network interfaces that can be used by user space programms to read and write IP packets as tho
	if err != nil{
		return nil, fmt.Errorf("Failed to open /dev/net/tun :%v", err)
	}
	
	var ifr [18]byte
	copy(ifr[:], []byte(name))
	const IFF_TUN = 0x0001
	const IFF_NO_PI = 0x1000
	flags := IFF_TUN | IFF_NO_PI
	*(*uint16)(unsafe.Pointer(&ifr[16])) = uint16(flags)

	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, file.Fd(), uintptr(syscall.TUNSETIFF), uintptr(unsafe.Pointer(&ifr)))
	if errno != 0{
		return nil, fmt.Errorf("ioctl TUNSETIFF failed : %v", errno)
	}

	tunIf := &Interface{
		File: file,
		Name: name,
	}
	
	return tunIf, nil // return the newly made tunnel interface if there are no errors.
}

func (iface *Interface) ReadLoop(ctx context.Context,  out chan <-[]byte) error { // `<-` channel syntax, can be used to read and write values between go routines.
	buf := make([]byte, 65535)
	for {
		select{
		case <- ctx.Done():
			return nil
		default: 	
			n , err := iface.File.Read(buf)
			if err != nil{
				return fmt.Errorf("TUN read failed: %v", err)
			}
			// send a copy of the packet to the channel
			packet := make([]byte, n)
			copy(packet, buf[:n])
			out <- packet
		}
	}
}

func  (iface *Interface) WriteLoop(ctx context.Context,  in <- chan []byte) error{
  for {
	 select{
	  case <- ctx.Done():
		 return nil
	  case packet := <- in:
		 _, err := iface.File.Write(packet)
		 if err != nil{
			 return fmt.Errorf("TUN write failed: %v", err)
		  }
	  }
  }
}

func  (iface *Interface) Close() error{
	return iface.File.Close()
} 
