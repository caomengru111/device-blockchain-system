# fabric-mims(ZH)

基于区块链和Hyperledger Fabric的医疗信息管理系统

> 本系统参考: https://github.com/togettoyou/fabric-realty



## 教程

### 环境要求

1. Linux / Mac OS
2. Docker、Docker Compose
3. Golang(>1.18)
4. Node(14.x)




### 启动 (本地环境)

1. 在 `fabric-mims/network`目录执行 `./start.sh`，启动区块链网络.
2. 在 `fabric-mims/application/server` 目录执行 `go run main.go`，启动系统后端.
3. 在 `fabric-mims/ai_server`目录执行`export DEEPSEEK_API_KEY=你的KEY`及`python3 app.py`
3. 在 `fabric-mims/application/web` 目录执行 `yarn run dev` ，启动系统前端.
4. 在 `fabric-mims/network/explorer` 目录执行 `./start.sh` ，启动区块链浏览器.


