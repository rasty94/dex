# keystone.wsgi.api lee sys.argv con oslo.config al importarse y rechaza los
# argumentos de gunicorn. Se los quitamos antes de cargarlo.
import sys

sys.argv = sys.argv[:1]

from keystone.wsgi.api import application  # noqa: E402,F401
