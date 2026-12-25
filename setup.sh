#!/bin/sh
# Creates .env with random passwords. Run once.
set -eu
cd "$(dirname "$0")"
[ ! -e .env ] || { echo ".env มีอยู่แล้ว ไม่แก้ไข"; exit 0; }
umask 077
random() { od -An -N24 -tx1 /dev/urandom | tr -d ' \n'; }
cat > .env <<EOF
GRAFANA_PASSWORD=$(random)
AUTH_TOKEN=$(random)

# แจ้งเตือนเข้า LINE (ไม่บังคับ) ใส่สองค่าล่าง แล้วแก้บรรทัดนี้เป็น COMPOSE_PROFILES=line
COMPOSE_PROFILES=
LINE_CHANNEL_ACCESS_TOKEN=
LINE_TO=
EOF
echo "สร้าง .env แล้ว รหัสผ่าน Grafana ของผู้ใช้ admin อยู่ในนั้น"
