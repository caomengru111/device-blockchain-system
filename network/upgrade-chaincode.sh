#!/bin/bash
#
# 整网已用 start.sh 拉起、且容器在跑时：仅升级链码（勿执行 stop 清卷）。
# Fabric 1.4：无 lifecycle package 步骤；peer chaincode install -p chaincode 会在容器内编译源码，即「打包+安装」。
#
# 一键入口（会先尝试 docker-compose up）：./publish-chaincode.sh
#
# 用法（必须在 network 目录）：
#   ./upgrade-chaincode.sh
#   CC_VERSION=1.0.2 ./upgrade-chaincode.sh   # 每次升级版本号必须高于当前通道上的版本
#
# 说明：
# - 「停止/再启动」docker-compose 不会丢链码版本，一般不必跑本脚本。
# - 只有改了 chaincode/ 源码、需要新逻辑时才跑；且 CC_VERSION 要递增（相对 start.sh 默认 1.0.0）。
# - upgrade 会再次执行 Init()；链码 Init 已做幂等（已有内置管理员账户则跳过种子写入），一般不会破坏已有账户与业务数据。
#

set -e

CC_VERSION="${CC_VERSION:-1.0.1}"
CC_NAME="fabric-mims"
CHANNEL="appchannel"
ORDERER="orderer.regulator.com:7050"

InspectionPeer0Cli="CORE_PEER_ADDRESS=peer0.inspection.com:7051 CORE_PEER_LOCALMSPID=InspectionMSP CORE_PEER_MSPCONFIGPATH=/etc/hyperledger/peer/inspection.com/users/Admin@inspection.com/msp"
InspectionPeer1Cli="CORE_PEER_ADDRESS=peer1.inspection.com:7051 CORE_PEER_LOCALMSPID=InspectionMSP CORE_PEER_MSPCONFIGPATH=/etc/hyperledger/peer/inspection.com/users/Admin@inspection.com/msp"
MaintenancePeer0Cli="CORE_PEER_ADDRESS=peer0.maintenance.com:7051 CORE_PEER_LOCALMSPID=MaintenanceMSP CORE_PEER_MSPCONFIGPATH=/etc/hyperledger/peer/maintenance.com/users/Admin@maintenance.com/msp"
MaintenancePeer1Cli="CORE_PEER_ADDRESS=peer1.maintenance.com:7051 CORE_PEER_LOCALMSPID=MaintenanceMSP CORE_PEER_MSPCONFIGPATH=/etc/hyperledger/peer/maintenance.com/users/Admin@maintenance.com/msp"

echo "将安装并升级链码至版本: ${CC_VERSION}"
echo ""

if ! docker ps --format '{{.Names}}' | grep -qx 'cli'; then
  echo "请先在本目录启动网络: docker-compose up -d（并确保容器 cli 在运行）"
  exit 1
fi

install_one() {
  local label="$1"
  local env="$2"
  echo ">>> install [$label] ${CC_NAME} ${CC_VERSION}"
  docker exec cli bash -c "$env peer chaincode install -n ${CC_NAME} -v ${CC_VERSION} -l golang -p chaincode"
}

install_one "Inspection peer0" "$InspectionPeer0Cli"
install_one "Inspection peer1" "$InspectionPeer1Cli"
install_one "Maintenance peer0" "$MaintenancePeer0Cli"
install_one "Maintenance peer1" "$MaintenancePeer1Cli"

echo ""
echo ">>> upgrade（背书策略与 start.sh 中 instantiate 一致）"
docker exec cli bash -c "$InspectionPeer0Cli peer chaincode upgrade -o ${ORDERER} -C ${CHANNEL} -n ${CC_NAME} -l golang -v ${CC_VERSION} -c '{\"Args\":[\"init\"]}' -P \"AND ('InspectionMSP.member','MaintenanceMSP.member')\""

echo "等待链码容器拉起..."
sleep 5

echo ""
docker exec cli bash -c "$InspectionPeer0Cli peer chaincode invoke -C ${CHANNEL} -n ${CC_NAME} -c '{\"Args\":[\"hello\"]}'"
echo ""
echo "[完成] 当前通道链码版本应为 ${CC_VERSION}。"
