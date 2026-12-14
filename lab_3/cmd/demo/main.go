package main

import "log"

func main() {
	if err := runFieldDemo(); err != nil {
		log.Fatal(err)
	}
	if err := runCipherDemo(); err != nil {
		log.Fatal(err)
	}
}
