# Keystone minimo para probar el conector de dex en local. No es un despliegue:
# SQLite, sin TLS, sin memcached y con un admin de contrasena conocida.
FROM python:3.12-slim

# Keystone 30.0.0 es la serie 2026.2. Las restricciones de esa serie fijan sus
# dependencias en las versiones con las que OpenStack la publica.
ARG KEYSTONE_VERSION=30.0.0
ARG OPENSTACK_SERIES=2026.2
RUN pip install --no-cache-dir \
      -c "https://releases.openstack.org/constraints/upper/${OPENSTACK_SERIES}" \
      "keystone==${KEYSTONE_VERSION}" python-openstackclient gunicorn

COPY keystone.conf /etc/keystone/keystone.conf
COPY entrypoint.sh seed.sh /usr/local/bin/
COPY wsgi.py /opt/keystone/wsgi.py

EXPOSE 5000
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
