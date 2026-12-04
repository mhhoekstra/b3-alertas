package main

import (
	"fmt"
	"time"
)

func main() {
	agora := time.Now().Format("02/01/2006 15:04:05")
	fmt.Println("b3-alertas iniciado em", agora)
}
