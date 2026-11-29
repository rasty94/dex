curl -L -X POST 'https://backup-pre.frikiteam.es/webconsole/openIdLogin.do' \
-H 'Content-Type: application/x-www-form-urlencoded' \
--data-urlencode 'clientId=commvault-client' \
--data-urlencode "idToken=${TOKEN:?exporta TOKEN con un ID token válido}"
