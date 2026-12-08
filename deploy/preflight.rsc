# Inventário inicial de leitura. Executar no terminal do RouterOS.
/system/resource/print
/system/package/print where name=container
/system/device-mode/print
/disk/print
/interface/veth/print
/interface/bridge/print where name=bridge-jekitik
/ip/service/print where name=www-ssl
