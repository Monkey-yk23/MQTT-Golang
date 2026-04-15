package main

import (
	"context"
	"go-iot/main/internal/handler"
	"go-iot/main/internal/mqtt"
	"go-iot/main/internal/service"
	"go-iot/main/internal/store"
	"go-iot/main/internal/worker"
	"log"
	"os"
	"os/signal"
)

func main() {
	st := store.NewMemory()
	svc := service.NewReadingService(st)
	pool := worker.NewWorkerPool()
	pool.Start(5, svc)

	h := handler.NewMessageHandler(pool)
	sub := mqtt.NewSubscriber("tcp://mosquitto:1883", h)

	log.Println("MQTT backend running...")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go func() {
		if err := sub.Start(); err != nil {
			log.Fatal(err)
		}
	}()
	<-ctx.Done()

	pool.Stop()
	pool.Wait()

}
