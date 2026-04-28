package main

import (
	"fmt"
	"strings"
)

func main() {
	//var email string = ""
	userName := "Ngozi Ogar"
	email := string(userName[0]) + string(userName[6:]) + "@01edu.net"
	fmt.Println("Your Email address is :", strings.ToLower(email))

}
