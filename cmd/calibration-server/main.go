// Package main 是校准运行编排服务的 HTTP 入口。
// 它根据 CALIBRATION_ADDR 环境变量决定监听地址，默认 127.0.0.1:18091。
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/calibration-orchestrator/internal/engine"
	"example.com/calibration-orchestrator/internal/httpapi"
	"example.com/calibration-orchestrator/internal/store"
)

// defaultAddr 是未设置 CALIBRATION_ADDR 时使用的监听地址。
const defaultAddr = "127.0.0.1:18091"

// readTimeout 与 writeTimeout 限制单次请求处理时长，避免连接悬挂。
const (
	readTimeout  = 10 * time.Second
	writeTimeout = 15 * time.Second
	idleTimeout  = 60 * time.Second
)

func main() {
	addr := os.Getenv("CALIBRATION_ADDR")
	if addr == "" {
		addr = defaultAddr
	}
	srv := buildServer(addr)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		log.Printf("calibration server listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()
	<-ctx.Done()
	log.Println("shutting down calibration server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}

// buildServer 组装依赖并构造 http.Server。
func buildServer(addr string) *http.Server {
	storage := store.New()
	eng := engine.New(storage, nil, nil)
	handlers := httpapi.NewHandlers(eng)
	router := httpapi.NewRouter(handlers)
	return &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		IdleTimeout:  idleTimeout,
	}
}
