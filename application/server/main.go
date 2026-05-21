package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"application/blockchain"
	"application/pkg/cron"
	"application/routers"
)

func main() {
	// 将工作目录固定为可执行文件/本文件所在目录，使 config-local-dev.yaml 与 cryptoconfig 相对路径始终指向 network/crypto-config
	// （从项目根目录或 IDE 启动时，否则会出现 user not found）
	if _, file, _, ok := runtime.Caller(0); ok {
		dir := filepath.Dir(file)
		if err := os.Chdir(dir); err != nil {
			log.Fatalf("切换工作目录失败: %v", err)
		}
	}

	timeLocal, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		log.Printf("时区设置失败 %s", err)
	}
	time.Local = timeLocal

	blockchain.Init()
	go cron.Init()

	endPoint := fmt.Sprintf("0.0.0.0:%d", 8888)
	server := &http.Server{
		Addr:    endPoint,
		Handler: routers.InitRouter(),
	}
	log.Printf("[info] start http server listening %s", endPoint)
	if err := server.ListenAndServe(); err != nil {
		log.Printf("start http server failed %s", err)
	}
}
