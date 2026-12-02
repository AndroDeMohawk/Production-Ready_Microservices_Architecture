package main

import (
	"context"

	"github.com/AndroDeMohawk/Production-Ready_Microservices_Architecture/assembly/internal/app"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load("./../../core.env")
	application := app.New(context.Background())
	application.Run()
}
