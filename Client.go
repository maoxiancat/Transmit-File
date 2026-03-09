package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"strconv"

	"github.com/schollz/progressbar/v3"
)

func main() {
	fmt.Println("客户端启动成功")
	connect, err1 := net.Dial("tcp", "127.0.0.1:1111")
	if err1 != nil {
		fmt.Println("客户端连接失败：", err1)
		return
	} else {
		fmt.Println("客户端连接成功", connect)
	}
	defer connect.Close()

	for {
		fmt.Print("文件名称: ")
		var file_name string
		fmt.Scanln(&file_name)

		n1, err1 := connect.Write([]byte(file_name))
		if err1 != nil {
			fmt.Println("连接失败：", err1)
		}
		fmt.Printf("终端数据通过客户端发送成功，发送了%d字节的数据： \n", n1)

		fmt.Print("文件路径: ")
		var file_path string
		fmt.Scanln(&file_path)
		fmt.Println()

		file_info, err3 := os.Stat(file_path)
		if err3 != nil {
			fmt.Println("找不到文件:", err3)
		}
		file_size := file_info.Size()
		n3, err4 := connect.Write([]byte(strconv.Itoa(int(file_size))))
		if err4 != nil {
			fmt.Println("连接失败：", err4)
		}
		fmt.Printf("终端数据通过客户端发送成功，发送了%d字节的数据： \n", n3)

		file, err4 := os.Open(file_path)
		if err4 != nil {
			fmt.Println("文件打开失败:", err4)
		}
		defer file.Close()

		buffer := make([]byte, 4096)
		progressbar := progressbar.DefaultBytes(file_size, "传输进度")
		for {
			n, err5 := file.Read(buffer)
			if err5 != nil && err5 != io.EOF {
				fmt.Println("读取文件失败:", err5)
			}
			if n == 0 {
				break
			}
			_, err6 := connect.Write(buffer[:n])
			if err6 != nil {
				fmt.Println("文件传输失败:", err6)
			}
			progressbar.Add(n)
		}
		fmt.Println("文件传输成功")
	}
}
