#!/usr/bin/env bash
set -euo pipefail

image="${1:?informe a imagem local}"
work="$(mktemp -d)"
container="jekitik-smoke-$(basename "$work" | tr '[:upper:]' '[:lower:]')"
volume="${container}-data"
cleanup() {
  docker rm -f "$container" >/dev/null 2>&1 || true
  docker volume rm "$volume" >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT
# Never print environment variables or disposable authentication credentials.
trap 'rc=$?; echo "Smoke OCI falhou na linha $LINENO (rc=$rc)" >&2; docker inspect --format "Running={{.State.Running}} ExitCode={{.State.ExitCode}} Error={{.State.Error}} Ports={{json .NetworkSettings.Ports}}" "$container" >&2 || true; docker logs --tail 30 "$container" >&2 || true; exit "$rc"' ERR
docker volume create "$volume" >/dev/null
mkdir -m 755 "$work/tls"
openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj '/CN=localhost'   -addext 'subjectAltName=DNS:localhost' -keyout "$work/tls/key.pem" -out "$work/tls/cert.pem" 2>/dev/null
# The certificate and key are disposable fixtures used only by the smoke test.
chmod 644 "$work/tls/key.pem"
setup_token="$(openssl rand -hex 24)"
test_password="$(openssl rand -hex 20)"
start() {
  docker create --cap-drop ALL --cap-add NET_BIND_SERVICE --sysctl net.ipv4.ip_unprivileged_port_start=1024 --name "$container" -p 127.0.0.1::443 -v "$volume:/data"     -e JEKITIK_TLS_CERT=/fixture/cert.pem -e JEKITIK_TLS_KEY=/fixture/key.pem -e JEKITIK_DNS_BIND=127.0.0.2     -e "JEKITIK_SETUP_TOKEN=$1" "$image" >/dev/null
  docker cp "$work/tls" "$container:/fixture"
  docker start "$container" >/dev/null
  wait_portal
}
wait_portal() {
  for attempt in {1..45}; do
    local port
    port="$(docker inspect --format '{{with (index .NetworkSettings.Ports "443/tcp")}}{{(index . 0).HostPort}}{{end}}' "$container")"
    if [[ "$(docker inspect --format '{{.State.Running}}' "$container")" != true ]]; then
      break
    fi
    if [[ -z "$port" ]]; then
      sleep 1
      continue
    fi
    origin="https://localhost:$port"
    if curl -fsS --cacert "$work/tls/cert.pem" "$origin/api/session" > "$work/session.json" 2>/dev/null; then return; fi
    sleep 1
  done
  docker logs "$container"
  return 1
}
post() {
  curl -fsS --cacert "$work/tls/cert.pem" -c "$work/cookies" -H "Origin: $origin"     -H 'Content-Type: application/json' --data "$2" "$origin/api/$1"
}
echo "Etapa 1: inicializar imagem e autenticar"
start "$setup_token"
jq -e '.setup == true' "$work/session.json" >/dev/null
post setup "$(jq -cn --arg password "$test_password" --arg token "$setup_token" '{username:"smoke-admin", $password, $token}')"   | jq -e '.username == "smoke-admin"' >/dev/null
curl -fsS --cacert "$work/tls/cert.pem" -b "$work/cookies" "$origin/api/devices" | jq -e '.devices == []' >/dev/null
echo "Etapa 2: validar capabilities e bind das portas padrão"
# Require actual file capability, not Docker's usual unprivileged port threshold.
curl -fsS --cacert "$work/tls/cert.pem" -b "$work/cookies" -H "Origin: $origin" -H 'Content-Type: application/json' --data '{"Confirm":true,"Action":"ports"}' "$origin/api/dns/diagnostics" | jq -e '.diagnostics.uid==65532 and .diagnostics.gid==65532 and .diagnostics.unprivilegedPortStart=="1024" and .diagnostics.CapEff=="0000000000000000" and .diagnostics.CapPrm=="0000000000000400" and .diagnostics.CapBnd=="0000000000000400" and ([.diagnostics.ports[]|select(.Port=="53" or .Port=="80")|.Status]|all(.=="bind_ok"))' >/dev/null
# Check the resolver binds privileged ports as the image's non-root user.
dnsconfig=$(jq -cn '{Confirm:true,Config:{Mode:"monitor",ACL:["127.0.0.0/8"],Upstreams:["127.0.0.1:9"],Routes:[],Scoped:[],Block:"nxdomain",Retention:7}}')
curl -fsS --cacert "$work/tls/cert.pem" -b "$work/cookies" -H "Origin: $origin" -H 'Content-Type: application/json' --data "$dnsconfig" "$origin/api/dns/service" | jq -e '.live==true and .port=="53" and .noticePort=="80"' >/dev/null
echo "Etapa 3: reiniciar a mesma instância e redescobrir porta HTTPS dinâmica"
# Docker may assign another ephemeral host port on restart. Never reuse the old origin.
previous_origin="$origin"
docker restart "$container" >/dev/null
wait_portal
echo "Portal de teste antes: $previous_origin; depois: $origin"
jq -e '.setup == false' "$work/session.json" >/dev/null
# Reauthenticate through the current origin, without assuming a surviving session.
post login "$(jq -cn --arg password "$test_password" '{username:"smoke-admin", $password}')" | jq -e '.username == "smoke-admin"' >/dev/null
curl -fsS --cacert "$work/tls/cert.pem" -b "$work/cookies" "$origin/api/dns/service" > "$work/dns-state.json"
jq -e '.live==true and .effectiveMode=="monitor" and .config.Mode=="monitor" and .appliedConfig.Mode=="monitor"' "$work/dns-state.json" >/dev/null || { jq '{live,state,effectiveMode,attempt}' "$work/dns-state.json" >&2; exit 1; }
curl -fsS --cacert "$work/tls/cert.pem" -b "$work/cookies" -H "Origin: $origin" -H 'Content-Type: application/json' --data '{"Confirm":true,"Action":"ports"}' "$origin/api/dns/diagnostics" | jq -e '([.diagnostics.ports[]|select(.Port=="53" or .Port=="80")|.Status]==["active","active","active"])' >/dev/null
echo "Persistência e listeners após reinício aprovados"
dnsconfig=$(jq -cn '{Confirm:true,Config:{Mode:"disabled",ACL:[],Upstreams:[],Routes:[],Scoped:[],Block:"nxdomain",Retention:7}}')
curl -fsS --cacert "$work/tls/cert.pem" -b "$work/cookies" -H "Origin: $origin" -H 'Content-Type: application/json' --data "$dnsconfig" "$origin/api/dns/service" | jq -e '.live==false and .config.Mode=="disabled"' >/dev/null
echo "Etapa 4: desativação e recuperação de volume"
docker stats "$container" --no-stream --format 'CPU={{.CPUPerc}} Memória={{.MemUsage}}'
docker image inspect "$image" --format 'Arquitetura={{.Architecture}} Tamanho local={{.Size}} bytes'
docker rm -f "$container" >/dev/null
start ""
jq -e '.setup == false' "$work/session.json" >/dev/null
post login "$(jq -cn --arg password "$test_password" '{username:"smoke-admin", $password}')"   | jq -e '.username == "smoke-admin"' >/dev/null

echo "Etapa 5: validar permissões da identidade TLS"
# Validate an application-generated key in the VM against another Linux UID.
docker rm -f "$container" >/dev/null
docker run -d --cap-drop ALL --cap-add NET_BIND_SERVICE --sysctl net.ipv4.ip_unprivileged_port_start=1024 --name "$container" -p 127.0.0.1::443 -v "$volume:/data" -e JEKITIK_TLS_HOST=localhost "$image" >/dev/null
for attempt in {1..20}; do
  if docker cp "$container:/data/tls-identity/public.pem" "$work/managed.crt" 2>/dev/null; then break; fi
  sleep 1
done
port="$(docker inspect --format '{{(index (index .NetworkSettings.Ports "443/tcp") 0).HostPort}}' "$container")"
curl -fsS --cacert "$work/managed.crt" "https://localhost:$port/api/session" >/dev/null
docker exec "$container" /jekitik tls-metadata /data/tls-identity/private.pem | jq -e '.process_uid==65532 and .key.mode=="0600" and .parent.mode=="0700" and .readable' >/dev/null
# EACCES on traversal is expected. An unexpectedly readable key fails this test.
if docker exec --user=65531 "$container" /jekitik tls-metadata /data/tls-identity/private.pem >"$work/other.json" 2>"$work/other.err"; then
  jq -e '.readable==false and .process_uid==65531' "$work/other.json" >/dev/null
else
  grep -qi 'permission denied' "$work/other.err"
fi
