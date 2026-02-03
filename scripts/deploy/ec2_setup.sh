#!/bin/bash
# Deployment script for EC2
# This script should be run on the EC2 instance after extracting the payload

set -e

APP_DIR="/home/ec2-user/chi-notes"
UI_DIR="$APP_DIR/chi-notes-next"

echo "Step 1: Installing dependencies..."
sudo dnf update -y
sudo dnf install -y nginx git

# Install Node.js via NVM
if ! command -v nvm &> /dev/null; then
    echo "Installing NVM..."
    curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.40.4/install.sh | bash
    export NVM_DIR="$HOME/.nvm"
    [ -s "$NVM_DIR/nvm.sh" ] && \. "$NVM_DIR/nvm.sh"
fi

nvm install --lts
nvm use --lts

echo "Step 2: Preparing directories..."
mkdir -p "$APP_DIR/logs"
mkdir -p "$APP_DIR/data"

echo "Step 3: Extracting UI source..."
tar -xzvf chinotes_ui_src.tar.gz -C "$APP_DIR"

echo "Step 4: Building UI..."
cd "$UI_DIR"
npm install
npm run build

echo "Step 5: Configuring Services..."
sudo cp "$APP_DIR/scripts/deploy/api.service" /etc/systemd/system/
sudo cp "$APP_DIR/scripts/deploy/ui.service" /etc/systemd/system/

sudo systemctl daemon-reload
sudo systemctl enable api.service
sudo systemctl enable ui.service
sudo systemctl restart api.service
sudo systemctl restart ui.service

echo "Step 6: Configuring Nginx..."
sudo cp "$APP_DIR/scripts/deploy/nginx.conf" /etc/nginx/conf.d/chi-notes.conf
sudo systemctl restart nginx

echo "Deployment complete! Visit http://notes.tnchi.com"
echo "Note: Run 'sudo certbot --nginx' to enable HTTPS later."
