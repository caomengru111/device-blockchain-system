#!/bin/bash

echo -e "\n"
echo "检查操作系统类型"
if [[ `uname` == 'Darwin' ]]; then
  echo "当前操作系统是 Mac"
  export PATH=${PWD}/hyperledger-fabric-darwin-amd64-1.4.12/bin:$PATH
elif [[ `uname` == 'Linux' ]]; then
  echo "当前操作系统是 Linux"
  export PATH=${PWD}/hyperledger-fabric-linux-amd64-1.4.12/bin:$PATH
else
  echo "当前操作系统不是 Mac 或 Linux，脚本无法继续执行！"
  exit 1
fi

echo -e "\n"
echo "一、清理环境"
echo "清除链码容器、链码镜像、Hyperledger Fabric网络的配置和数据"
./stop.sh

echo -e "\n\n\n"
echo "二、生成证书与 MSP（crypto-config）"
echo "包含：排序组织 Regulator(regulator.com)，Peer 组织 Inspection(inspection.com)、Maintenance(maintenance.com)"
cryptogen generate --config=./crypto-config.yaml

echo -e "\n\n\n"
echo "三、生成系统通道创世区块"
configtxgen -profile TwoOrgsOrdererGenesis -outputBlock ./config/genesis.block -channelID first-channel

echo -e "\n\n\n"
echo "四、生成应用通道配置 appchannel.tx"
configtxgen -profile TwoOrgsChannel -outputCreateChannelTx ./config/appchannel.tx -channelID appchannel

echo -e "\n\n\n"
echo "五、为 Inspection 组织生成锚节点更新"
configtxgen -profile TwoOrgsChannel -outputAnchorPeersUpdate ./config/InspectionAnchor.tx -channelID appchannel -asOrg Inspection

echo -e "\n\n\n"
echo "六、为 Maintenance 组织生成锚节点更新"
configtxgen -profile TwoOrgsChannel -outputAnchorPeersUpdate ./config/MaintenanceAnchor.tx -channelID appchannel -asOrg Maintenance

echo -e "\n\n\n"
echo "七、启动 Docker 网络"
docker-compose up -d
echo "正在等待节点启动，等待10秒"
sleep 10

InspectionPeer0Cli="CORE_PEER_ADDRESS=peer0.inspection.com:7051 CORE_PEER_LOCALMSPID=InspectionMSP CORE_PEER_MSPCONFIGPATH=/etc/hyperledger/peer/inspection.com/users/Admin@inspection.com/msp"
InspectionPeer1Cli="CORE_PEER_ADDRESS=peer1.inspection.com:7051 CORE_PEER_LOCALMSPID=InspectionMSP CORE_PEER_MSPCONFIGPATH=/etc/hyperledger/peer/inspection.com/users/Admin@inspection.com/msp"
MaintenancePeer0Cli="CORE_PEER_ADDRESS=peer0.maintenance.com:7051 CORE_PEER_LOCALMSPID=MaintenanceMSP CORE_PEER_MSPCONFIGPATH=/etc/hyperledger/peer/maintenance.com/users/Admin@maintenance.com/msp"
MaintenancePeer1Cli="CORE_PEER_ADDRESS=peer1.maintenance.com:7051 CORE_PEER_LOCALMSPID=MaintenanceMSP CORE_PEER_MSPCONFIGPATH=/etc/hyperledger/peer/maintenance.com/users/Admin@maintenance.com/msp"

echo -e "\n\n\n"
echo "八、创建通道 appchannel"
docker exec cli bash -c "$InspectionPeer0Cli peer channel create -o orderer.regulator.com:7050 -c appchannel -f /etc/hyperledger/config/appchannel.tx"

echo -e "\n\n\n"
echo "九、各 Peer 加入通道"
docker exec cli bash -c "$InspectionPeer0Cli peer channel join -b appchannel.block"
docker exec cli bash -c "$InspectionPeer1Cli peer channel join -b appchannel.block"
docker exec cli bash -c "$MaintenancePeer0Cli peer channel join -b appchannel.block"
docker exec cli bash -c "$MaintenancePeer1Cli peer channel join -b appchannel.block"

echo -e "\n\n\n"
echo "十、更新锚节点"
docker exec cli bash -c "$InspectionPeer0Cli peer channel update -o orderer.regulator.com:7050 -c appchannel -f /etc/hyperledger/config/InspectionAnchor.tx"
docker exec cli bash -c "$MaintenancePeer0Cli peer channel update -o orderer.regulator.com:7050 -c appchannel -f /etc/hyperledger/config/MaintenanceAnchor.tx"

echo -e "\n\n\n"
echo "十一、安装链码"
docker exec cli bash -c "$InspectionPeer0Cli peer chaincode install -n fabric-mims -v 1.0.0 -l golang -p chaincode"
docker exec cli bash -c "$MaintenancePeer0Cli peer chaincode install -n fabric-mims -v 1.0.0 -l golang -p chaincode"

echo -e "\n\n\n"
echo "十二、实例化链码"
docker exec cli bash -c "$InspectionPeer0Cli peer chaincode instantiate -o orderer.regulator.com:7050 -C appchannel -n fabric-mims -l golang -v 1.0.0 -c '{\"Args\":[\"init\"]}' -P \"AND ('InspectionMSP.member','MaintenanceMSP.member')\""

echo "正在等待链码实例化完成，等待5秒"
sleep 5

echo -e "\n\n\n"
echo "十三、验证链码调用"
docker exec cli bash -c "$InspectionPeer0Cli peer chaincode invoke -C appchannel -n fabric-mims -c '{\"Args\":[\"hello\"]}'"

if docker exec cli bash -c "$MaintenancePeer0Cli peer chaincode invoke -C appchannel -n fabric-mims -c '{\"Args\":[\"hello\"]}'" 2>&1 | grep "Chaincode invoke successful"; then
  echo "[Successful] network 部署成功。可执行 docker-compose stop 暂停（数据在 Volume 中）。"
  exit 0
fi

echo "[Failed] network 未部署成功，请根据日志排查。"
