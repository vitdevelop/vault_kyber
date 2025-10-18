package main

import "vault_kyber/server"

func main() {
	s := server.New()
	s.Start()
}
