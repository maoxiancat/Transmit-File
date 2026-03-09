package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
)

func main() {
	fmt.Println("服务器启动成功")

	listen, err1 := net.Listen("tcp", "127.0.0.1:1111")
	defer listen.Close()
	if err1 != nil {
		fmt.Println("端口监听失败: ", err1)
	}
	connect, err2 := listen.Accept()
	if err2 != nil {
		fmt.Println("客户端连接失败: ", err2)
	} else {
		fmt.Printf("客户端连接成功：%v，接收到的客户端信息：%v\n", connect, connect.RemoteAddr().String())
	}
	defer connect.Close()

	for {
		buf := make([]byte, 1024)
		n1, err3 := connect.Read(buf)
		if err3 != nil {
			fmt.Println("读取失败：", err3)
		}
		fmt.Println("接收到的数据：", string(buf[:n1]))
		file_name := string(buf[:n1])

		n2, err4 := connect.Read(buf)
		if err4 != nil {
			fmt.Println("读取失败：", err4)
		}
		fmt.Println("接收到的数据：", string(buf[:n2]))
		file_size := string(buf[:n2])

		file, err5 := os.Create(file_name)
		if err5 != nil {
			fmt.Println("创建文件失败:", err5)
		}
		defer file.Close()

		r := int64(0)
		buffer := make([]byte, 4096)
		file_size_int, _ := strconv.Atoi(file_size)
		fmt.Println(file_size + "字节")
		for r < int64(file_size_int) {
			n, err := connect.Read(buffer)
			if err != nil && err != io.EOF {
				fmt.Println("读取文件失败:", err)
				return
			}
			_, err = file.Write(buffer[:n])
			if err != nil {
				fmt.Println("写入文件失败:", err)
				return
			}
			r += int64(n)
		}
		fmt.Println("接受文件成功")
	}
}
