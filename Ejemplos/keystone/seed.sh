#!/bin/sh
# Los usuarios con los que se prueba el conector. Ver README.md.
set -eu

export OS_AUTH_URL=http://localhost:5000/v3
export OS_USERNAME=admin
export OS_PASSWORD="${ADMIN_PASSWORD}"
export OS_USER_DOMAIN_NAME=Default
export OS_SYSTEM_SCOPE=all
export OS_IDENTITY_API_VERSION=3

# El usuario de servicio de dex, con el menor privilegio que propone la
# documentacion del conector (opcion A): reader con scope de sistema.
openstack user create --domain default --password dex-pass dex-service
openstack role add --user dex-service --system all reader

openstack project create --domain default demo
openstack group create --domain default developers
openstack group create --domain default admins

# Usuario normal: correo, dos grupos y un rol en un proyecto (fetchRoles).
openstack user create --domain default --password ana-pass --email ana@example.com ana
openstack group add user developers ana
openstack group add user admins ana
openstack role add --user ana --project demo member

# Usuario con segundo factor. El secreto es fijo para poder calcular el codigo
# desde fuera; las reglas MFA son las que hacen que Keystone pida el TOTP.
openstack user create --domain default --password totp-pass --email totp@example.com totp
openstack group add user developers totp
openstack credential create --type totp totp "${TOTP_SECRET}"
openstack user set totp \
  --enable-multi-factor-auth \
  --multi-factor-auth-rule password,totp
