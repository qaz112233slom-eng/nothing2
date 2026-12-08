package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	port := "30033"
	ln, err := net.Listen("tcp", "0.0.0.0:"+port)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	fmt.Printf("[*] Test server listening on 0.0.0.0:%s\n", port)
	fmt.Println("[*] Waiting for connection...")

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		fmt.Printf("[+] Got connection from: %s\n", conn.RemoteAddr().String())
		
		// نرسل رسالة للعميل عشان يتأكد
		conn.Write([]byte("HELLO_FROM_YOUR_PC\n"))
		
		// نقفل الاتصال بعد ثانية
		conn.Close()
	}
}
