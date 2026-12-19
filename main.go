package main

func main() {
	server, err := NewServer("localhost")

	if err != nil {
		panic(err)
	}

	server.Run()
}
