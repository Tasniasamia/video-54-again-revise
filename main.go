package main

import (
	"ecommercerev/cmd"
	"ecommercerev/config"
	"log"
)




func main(){
if err := config.LoadConfig(); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
cmd.Start();
}

