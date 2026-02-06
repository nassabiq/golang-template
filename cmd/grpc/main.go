package main

import (
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	app, cleanup, err := InitializeApp()
	if err != nil {
		log.Fatalf("failed to initialize app: %v", err)
	}
	defer cleanup()

	// =========================
	// GRPC Server
	// =========================
	lis, err := net.Listen("tcp", ":"+app.Config.GRPCPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// =========================
	// Graceful shutdown
	// =========================
	go func() {
		app.Logger.Info("🚀 gRPC server running", "port", app.Config.GRPCPort)
		if err := app.GRPCServer.Serve(lis); err != nil {
			app.Logger.Error("failed to serve", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	app.Logger.Info("🛑 Shutting down gRPC server...")
	app.GRPCServer.GracefulStop()
}
