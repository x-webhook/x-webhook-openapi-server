package main

import (
	"fmt"
	"os"

	"dim.io/webhook/webhook-openapi-server/internal/di"
	"github.com/joho/godotenv"
)

/**
 *
 */
func main() {
	_ = godotenv.Load()

	for _, env := range os.Environ() {
		fmt.Println(env)
	}
	app := di.App()
	app.Run()
}
