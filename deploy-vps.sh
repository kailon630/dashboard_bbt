#!/bin/bash
# deploy-vps.sh

# Configurações
VPS_USER="seu_usuario"
VPS_HOST="seu_vps_ip"
VPS_PATH="/home/$VPS_USER/dashboard-viagens"

echo "📦 Criando build local..."
docker build -t dashboard-viagens:latest .

echo "💾 Salvando imagem..."
docker save dashboard-viagens:latest | gzip > dashboard-viagens.tar.gz

echo "📤 Enviando para VPS..."
scp dashboard-viagens.tar.gz $VPS_USER@$VPS_HOST:$VPS_PATH/

echo "🚀 Fazendo deploy no VPS..."
ssh $VPS_USER@$VPS_HOST << 'EOF'
cd /home/$VPS_USER/dashboard-viagens
docker load < dashboard-viagens.tar.gz
docker-compose down
docker-compose up -d
docker image prune -f
rm dashboard-viagens.tar.gz
EOF

echo "🧹 Limpando arquivo local..."
rm dashboard-viagens.tar.gz

echo "✅ Deploy concluído!"
echo "🌐 Acesse: http://$VPS_HOST:3000"
