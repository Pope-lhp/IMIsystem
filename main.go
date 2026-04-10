package main

func main() {
	server := NewServer("127.0.0.1", 8888) //创建并初始化一个服务器
	server.Start()
}
