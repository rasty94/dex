#!/bin/sh
set -eu

mkdir -p /var/lib/keystone

# Solo la primera vez: la base, las claves y el admin. Un "docker compose
# restart" conserva lo que hay; "down" y "up" empiezan de cero.
if [ ! -f /var/lib/keystone/.bootstrapped ]; then
  keystone-manage db_sync
  keystone-manage fernet_setup --keystone-user root --keystone-group root
  keystone-manage credential_setup --keystone-user root --keystone-group root
  keystone-manage bootstrap \
    --bootstrap-password "${ADMIN_PASSWORD}" \
    --bootstrap-admin-url http://localhost:5000/v3/ \
    --bootstrap-public-url http://localhost:5000/v3/ \
    --bootstrap-internal-url http://localhost:5000/v3/ \
    --bootstrap-region-id RegionOne
  NEEDS_SEED=1
fi

gunicorn --chdir /opt/keystone --bind 0.0.0.0:5000 --workers 2 --access-logfile - wsgi:application &
pid=$!

if [ "${NEEDS_SEED:-0}" = 1 ]; then
  until python3 -c "import urllib.request; urllib.request.urlopen('http://localhost:5000/v3')" 2>/dev/null; do
    sleep 1
  done
  seed.sh
  touch /var/lib/keystone/.bootstrapped
  echo "keystone: listo y sembrado"
fi

wait "$pid"
