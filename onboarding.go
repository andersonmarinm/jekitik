package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type onboardingConfig struct {
	URL         string
	Protocol    string
	Port        int
	TLSHost     string
	Fingerprint string
	PrivateKey  string
	Isolated    bool
	ConnectIP   string
	Source      string
	Username    string
	Manual      bool
	CA          string
	Password    string
}

var hostPattern = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9.-]{0,252}$")
var secretPattern = regexp.MustCompile("^[a-f0-9]{64}$")
var restUserPattern = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_.-]{2,23}$")

func restUsername(c onboardingConfig) string {
	if c.Username == "" {
		return "jekitik"
	}
	return c.Username
}
func validRESTPassword(p string) bool {
	return len(p) >= 12 && len(p) <= 256 && !strings.ContainsAny(p, "\x00\r\n")
}

func validateRESTOrigin(origin string) error {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || !hostPattern.MatchString(u.Hostname()) || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || (u.Path != "" && u.Path != "/") || u.RawPath != "" {
		return errors.New("informe a origem HTTPS do RouterOS (hostname ou IPv4, sem /rest)")
	}
	if u.Port() != "" {
		p, err := strconv.Atoi(u.Port())
		if err != nil || p < 1 || p > 65535 {
			return errors.New("porta inválida")
		}
	}
	return nil
}

// A deployment hint is not a configured router or a credential. Invalid hints are ignored.
func defaultRESTURL() string {
	value := strings.TrimSpace(os.Getenv("JEKITIK_DEFAULT_REST_URL"))
	if len(value) > 512 || validateRESTOrigin(value) != nil {
		return ""
	}
	return value
}

func (a *application) onboardingDefaults(w http.ResponseWriter, r *http.Request) {
	result := map[string]string{"url": ""}
	if a.router == nil {
		result["url"] = defaultRESTURL()
		if ip := strings.TrimSpace(os.Getenv("JEKITIK_DEFAULT_REST_IP")); validPrivateIP(ip) {
			result["connectIP"] = ip
			if result["url"] == "" && os.Getenv("JEKITIK_DISCOVER_REST") == "true" {
				result["url"] = autoRESTOrigin(ip)
				if result["url"] == "" {
					result["discovery"] = "manual"
				} else {
					result["discovery"] = "detected"
				}
			}
		}
		if ip := strings.TrimSpace(os.Getenv("JEKITIK_DEFAULT_SOURCE_IP")); validPrivateIP(ip) {
			result["sourceIP"] = ip
		}
	}
	if a.router != nil {
		if ip := strings.TrimSpace(os.Getenv("JEKITIK_DEFAULT_REST_IP")); validPrivateIP(ip) {
			result["connectIP"] = ip
		}
		if ip := strings.TrimSpace(os.Getenv("JEKITIK_DEFAULT_SOURCE_IP")); validPrivateIP(ip) {
			result["sourceIP"] = ip
		}
		if _, e := readOnboarding(a.dataDir, "router-previous.json"); e == nil {
			result["rollbackAvailable"] = "true"
		}
	}
	respond(w, 200, result)
}

func validPrivateIP(value string) bool {
	ip, err := netip.ParseAddr(value)
	return err == nil && ip.Is4() && ip.IsPrivate()
}

func validateOnboarding(c onboardingConfig) error {
	switch protocolName(c) {
	case "rest":
		if err := validateRESTOrigin(c.URL); err != nil {
			return err
		}
		if c.ConnectIP != "" && !validPrivateIP(c.ConnectIP) {
			return errors.New("informe um IPv4 privado válido para conexão direta")
		}
		if c.PrivateKey != "" || c.Fingerprint != "" || c.TLSHost != "" || c.Isolated || c.Port != 0 {
			return errors.New("parâmetros de outro protocolo")
		}
	case "api", "api-ssl", "ssh":
		if !validPrivateIP(c.ConnectIP) || c.Port < 1 || c.Port > 65535 || c.URL != "" {
			return errors.New("informe IP privado e porta válidos")
		}
		if protocolName(c) == "api" && !c.Isolated {
			return errors.New("confirme rede local isolada; API sem criptografia")
		}
		if protocolName(c) != "api" && c.Isolated {
			return errors.New("aceite de API inválido")
		}
		if protocolName(c) == "ssh" {
			if !validFingerprint(c.Fingerprint) || c.TLSHost != "" || c.CA != "" {
				return errors.New("informe fingerprint SSH SHA256 conferido por canal confiável")
			}
			if len(c.PrivateKey) > 8192 {
				return errors.New("chave SSH inválida")
			}
		} else if c.PrivateKey != "" || c.Fingerprint != "" {
			return errors.New("parâmetros SSH inválidos")
		}
		if protocolName(c) == "api-ssl" && c.TLSHost != "" && !hostPattern.MatchString(c.TLSHost) {
			return errors.New("hostname TLS inválido")
		}
		if protocolName(c) == "api" && (c.CA != "" || c.TLSHost != "") {
			return errors.New("parâmetros TLS inválidos")
		}
	default:
		return errors.New("protocolo inválido")
	}
	source, err := netip.ParseAddr(c.Source)
	if err != nil || !source.Is4() || !source.IsPrivate() {
		return errors.New("informe o IPv4 privado de origem do container")
	}
	if !restUserPattern.MatchString(restUsername(c)) {
		return errors.New("usuário REST inválido (3–24 caracteres alfanuméricos, ponto, hífen ou sublinhado)")
	}
	if len(c.CA) > 32768 {
		return errors.New("CA excede o limite")
	}
	return nil
}

// Resolve and dial only RFC1918 IPv4, including on every subsequent connection.
var errPrivateDNS = errors.New("destino REST fora da rede privada")
var errRESTDNS = errors.New("resolução DNS indisponível")
var errRESTTCP = errors.New("conexão TCP REST indisponível")

func privateRouterDial(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip4", host)
	if err != nil {
		return nil, errRESTDNS
	}
	if len(ips) == 0 {
		return nil, errRESTDNS
	}
	for _, ip := range ips {
		if !ip.Is4() || !ip.IsPrivate() {
			return nil, errPrivateDNS
		}
	}
	dial := net.Dialer{Timeout: 4 * time.Second}
	for _, ip := range ips {
		conn, err := dial.DialContext(ctx, "tcp4", net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
	}
	return nil, errRESTTCP
}

func onboardingRouter(c onboardingConfig) (*router, error) {
	if err := validateOnboarding(c); err != nil {
		return nil, err
	}
	if protocolName(c) == "ssh" {
		return sshRouter(c)
	}
	if protocolName(c) != "rest" {
		return nativeRouter(c)
	}
	if !validRESTPassword(c.Password) {
		return nil, errors.New("credencial local inválida")
	}
	roots, err := x509.SystemCertPool()
	if err != nil {
		return nil, err
	}
	if c.CA != "" && !roots.AppendCertsFromPEM([]byte(c.CA)) {
		return nil, errors.New("CA inválida")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = privateRouterDial
	if c.ConnectIP != "" {
		origin, _ := url.Parse(c.URL)
		expectedPort := origin.Port()
		if expectedPort == "" {
			expectedPort = "443"
		}
		// Only the selected private destination; HTTPS hostname/SNI and certificate verification remain unchanged.
		transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil || !strings.EqualFold(host, origin.Hostname()) || port != expectedPort {
				return nil, errPrivateDNS
			}
			dial := net.Dialer{Timeout: 4 * time.Second}
			conn, err := dial.DialContext(ctx, "tcp4", net.JoinHostPort(c.ConnectIP, port))
			if err != nil {
				return nil, errRESTTCP
			}
			return conn, nil
		}
	}
	transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	return &router{endpoint: c.URL, username: restUsername(c), password: c.Password, protocol: "rest", client: &http.Client{
		Transport: transport, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

func readOnboarding(dir, name string) (onboardingConfig, error) {
	var c onboardingConfig
	path := filepath.Join(dir, name)
	if err := privateMode(path, 0600, false); err != nil {
		return c, err
	}
	f, err := os.Open(path)
	if err != nil {
		return c, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 131073))
	if err != nil || len(raw) > 131072 {
		return c, errors.New("arquivo de conexão inválido")
	}
	raw, err = decryptConfig(dir, raw)
	if err != nil {
		return c, err
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&c) != nil || d.Decode(new(any)) != io.EOF || (!validRESTPassword(c.Password) && !(protocolName(c) == "ssh" && c.PrivateKey != "")) {
		return c, errors.New("arquivo de conexão inválido")
	}
	return c, validateOnboarding(c)
}

func saveOnboarding(dir, name string, c onboardingConfig) error {
	f, err := os.CreateTemp(dir, ".router-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	raw, err := encryptConfig(dir, c)
	if err != nil {
		return err
	}
	if _, err = f.Write(raw); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, name))
}

// Only validated names, IPv4 and generated hexadecimal passwords are interpolated.
func integrationScript(c onboardingConfig) string {
	if c.Manual || validateOnboarding(c) != nil {
		return ""
	}
	if protocolName(c) != "rest" {
		return transportScript(c)
	}
	if !secretPattern.MatchString(c.Password) {
		return ""
	}
	user := restUsername(c)
	group := user + "-read"
	return fmt.Sprintf("{\n"+
		"  :local source %s;\n"+
		"  :local svc [/ip/service/find where name=\"www-ssl\" and dynamic=no];\n"+
		"  :if ([:len $svc] != 1) do={ :error \"Jekitik: confira www-ssl\"; }\n"+
		"  :if ([/ip/service/get $svc disabled] = true) do={ :error \"Jekitik: habilite HTTPS seguro antes de continuar\"; }\n"+
		"  :local cert [/ip/service/get $svc certificate];\n"+
		"  :if ([/ip/service/webserver/get rest-secure] != true) do={ :error \"Jekitik: habilite REST HTTPS\"; }\n"+
		"  :local plain [/ip/service/find where name=\"www\" and dynamic=no];\n"+
		"  :if ([:len $plain] != 1) do={ :error \"Jekitik: confira servico www\"; }\n"+
		"  :if (([/ip/service/get $plain disabled] = false) && ([/ip/service/webserver/get rest-plain] = true)) do={ :error \"Jekitik: REST HTTP ativo; solicite revisao administrativa independente\"; }\n"+
		"  :local api [/ip/service/find where name=\"api\" and dynamic=no];\n"+
		"  :if ([:len $api] != 1) do={ :error \"Jekitik: confira API TCP\"; }\n"+
		"  :if ([/ip/service/get $api disabled] = false) do={ :local origins [/ip/service/get $api available-from]; :if ([:len $origins] = 0) do={ :error \"Jekitik: API sem TLS sem restricao de origem; solicite revisao administrativa\"; }; :foreach prefix in=$origins do={ :if ($source in $prefix) do={ :error \"Jekitik: origem pode acessar API sem TLS; solicite revisao administrativa\"; } }; }\n"+
		"  :local allowed [/ip/service/get $svc available-from];\n"+
		"  :if ([:len $allowed] = 0) do={ :error \"Jekitik: restrinja origens do www-ssl antes de continuar\"; }\n"+
		"  :local permitted false;\n"+
		"  :foreach prefix in=$allowed do={ :if ($source in $prefix) do={ :set permitted true; } }\n"+
		"  :if (!$permitted) do={ :error \"Jekitik: autorize o IP do container em www-ssl\"; }\n"+
		"  :if (($cert = \"\") || ($cert = \"none\")) do={ :error \"Jekitik: configure certificado HTTPS\"; }\n"+
		"  :if (([:len [/user/find where name=\"%s\"]] > 0) || ([:len [/user/group/find where name=\"%s\"]] > 0)) do={ :error \"Jekitik: conta ou grupo existente; nao sobrescrito. Teste a conexao se ja executou este script.\"; }\n"+
		"  /user/group/add name=\"%s\" policy=read,api,rest-api;\n"+
		"  :onerror failure in={ /user/add name=\"%s\" group=\"%s\" address=($source . \"/32\") password=\"%s\" comment=\"Jekitik REST read-only\"; } do={ /user/group/remove [/user/group/find where name=\"%s\"]; :error \"Jekitik: falha ao criar conta\"; }\n"+
		"  :put \"Jekitik: conta criada. Volte ao portal e teste a conexao.\";\n"+
		"}", c.Source, user, group, group, user, group, c.Password, group)
}

func (a *application) onboardingAvailable(w http.ResponseWriter) bool {
	if a.activationPending {
		respond(w, 409, map[string]string{"error": "Reinicie somente este container para aplicar a conexão já validada."})
		return false
	}
	if !a.secure || a.dataDir == "" || a.inventory == nil {
		respond(w, 403, map[string]string{"error": "Assistente disponível somente no portal HTTPS."})
		return false
	}
	if a.router != nil {
		_, err := readOnboarding(a.dataDir, "router-connection.json")
		if err != nil || os.Getenv("JEKITIK_ROUTER_URL") != "" || os.Getenv("JEKITIK_ROUTER_USER") != "" || os.Getenv("JEKITIK_ROUTER_PASSWORD") != "" || os.Getenv("JEKITIK_ROUTER_PASSWORD_FILE") != "" {
			respond(w, 409, map[string]string{"error": "Integração externa ou configuração local indisponível. Nenhuma credencial foi alterada."})
			return false
		}
	}
	return true
}

func (a *application) generateOnboarding(w http.ResponseWriter, r *http.Request) {
	if !a.onboardingAvailable(w) {
		return
	}
	var c onboardingConfig
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
	d.DisallowUnknownFields()
	if d.Decode(&c) != nil || d.Decode(new(any)) != io.EOF || c.Manual || c.PrivateKey != "" {
		respond(w, 400, map[string]string{"error": "Parâmetros inválidos."})
		return
	}
	c.URL = strings.TrimSpace(c.URL)
	c.ConnectIP = strings.TrimSpace(c.ConnectIP)
	c.Source = strings.TrimSpace(c.Source)
	c.Username = strings.TrimSpace(c.Username)
	c.TLSHost = strings.TrimSpace(c.TLSHost)
	c.Fingerprint = strings.TrimSpace(c.Fingerprint)
	if err := validateOnboarding(c); err != nil {
		respond(w, 400, map[string]string{"error": err.Error()})
		return
	}
	// A manually supplied password is never placed in a generated script or returned.
	if c.Password != "" {
		if !validRESTPassword(c.Password) || c.Username == "" {
			respond(w, 400, map[string]string{"error": "Informe usuário dedicado e senha de 12–256 bytes."})
			return
		}
		c.Manual = true
		candidate, err := onboardingRouter(c)
		if err != nil {
			respond(w, 400, map[string]string{"error": "Parâmetros de conexão ou credencial inválidos."})
			return
		}
		candidate.closeIdle()
		if err = saveOnboarding(a.dataDir, "router-pending.json", c); err != nil {
			respond(w, 500, map[string]string{"error": "Falha ao guardar configuração local."})
			return
		}
		respond(w, 200, map[string]any{"manual": true, "script": ""})
		return
	}
	old, err := readOnboarding(a.dataDir, "router-pending.json")
	if err == nil {
		if old.Source != c.Source || restUsername(old) != restUsername(c) || old.URL != c.URL || old.ConnectIP != c.ConnectIP || protocolName(old) != protocolName(c) || old.Port != c.Port || old.TLSHost != c.TLSHost || old.Fingerprint != c.Fingerprint || old.Isolated != c.Isolated || old.CA != c.CA {
			respond(w, 409, map[string]string{"error": "Já existe uma tentativa pendente com parâmetros diferentes. Revise ou descarte a tentativa antes de gerar outro script."})
			return
		}
		if old.Manual || (protocolName(c) != "ssh" && !secretPattern.MatchString(old.Password)) {
			respond(w, 409, map[string]string{"error": "Há credencial manual pendente. Informe a senha novamente ou descarte a tentativa para gerar um novo script."})
			return
		}
		c.Password = old.Password
		c.PrivateKey = old.PrivateKey
	} else if errors.Is(err, os.ErrNotExist) {
		if protocolName(c) == "ssh" {
			c.PrivateKey, err = newSSHPrivateKey()
			if err != nil {
				respond(w, 500, map[string]string{"error": "Falha ao gerar chave SSH."})
				return
			}
		} else {
			raw := make([]byte, 32)
			if _, err = rand.Read(raw); err != nil {
				respond(w, 500, map[string]string{"error": "Falha ao gerar senha."})
				return
			}
			c.Password = hex.EncodeToString(raw)
		}
	} else {
		respond(w, 500, map[string]string{"error": "Configuração pendente inválida."})
		return
	}
	candidate, err := onboardingRouter(c)
	if err != nil {
		respond(w, 400, map[string]string{"error": "Parâmetros de conexão ou credencial inválidos."})
		return
	}
	candidate.closeIdle()
	if err = saveOnboarding(a.dataDir, "router-pending.json", c); err != nil {
		respond(w, 500, map[string]string{"error": "Falha ao guardar configuração local."})
		return
	}
	script := integrationScript(c)
	if script == "" {
		respond(w, 500, map[string]string{"error": "Script de integração indisponível."})
		return
	}
	respond(w, 200, map[string]string{"script": script})
}

// Explicitly discard only the unconfirmed local attempt. Never touch an active connection or RouterOS.
func (a *application) resetOnboarding(w http.ResponseWriter, r *http.Request) {
	if !a.onboardingAvailable(w) {
		return
	}
	var input struct {
		Confirm bool `json:"confirm"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	d.DisallowUnknownFields()
	if d.Decode(&input) != nil || d.Decode(new(any)) != io.EOF || !input.Confirm {
		respond(w, 400, map[string]string{"error": "Confirme o descarte da tentativa pendente."})
		return
	}
	if err := os.Remove(filepath.Join(a.dataDir, "router-pending.json")); err != nil && !errors.Is(err, os.ErrNotExist) {
		respond(w, 500, map[string]string{"error": "Não foi possível descartar a tentativa."})
		return
	}
	respond(w, 200, map[string]bool{"reset": true})
}

func (a *application) connectOnboarding(w http.ResponseWriter, r *http.Request) {
	if !a.onboardingAvailable(w) {
		return
	}
	var empty struct{}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	d.DisallowUnknownFields()
	if d.Decode(&empty) != nil || d.Decode(new(any)) != io.EOF {
		respond(w, 400, map[string]string{"error": "Solicitação inválida."})
		return
	}
	c, err := readOnboarding(a.dataDir, "router-pending.json")
	if err != nil {
		respond(w, 409, map[string]string{"error": "Gere o script primeiro."})
		return
	}
	candidate, err := onboardingRouter(c)
	if err != nil {
		respond(w, 400, map[string]string{"error": "Configuração de conexão inválida."})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	resource, checks, err := transportDiagnostic(ctx, candidate)
	if err != nil {
		candidate.closeIdle()
		respond(w, 502, map[string]any{"error": err.Error(), "checks": checks})
		return
	}
	replacing := a.router != nil
	if replacing {
		old, e := readOnboarding(a.dataDir, "router-connection.json")
		if e != nil || saveOnboarding(a.dataDir, "router-previous.json", old) != nil {
			candidate.closeIdle()
			respond(w, 500, map[string]string{"error": "Não foi possível preservar a conexão anterior."})
			return
		}
	}
	if err = saveOnboarding(a.dataDir, "router-connection.json", c); err != nil {
		candidate.closeIdle()
		respond(w, 500, map[string]string{"error": "Falha ao confirmar configuração local."})
		return
	}
	_ = os.Remove(filepath.Join(a.dataDir, "router-pending.json"))
	if replacing {
		a.activationPending = true
		candidate.closeIdle()
		respond(w, 200, map[string]any{"connected": true, "restartRequired": true, "model": resource["board-name"], "version": resource["version"], "checks": checks, "protocol": protocolName(c)})
		return
	}
	a.router = candidate
	a.inventory.router = candidate
	if a.pollContext != nil {
		go a.inventory.poll(a.pollContext)
	}
	respond(w, 200, map[string]any{"connected": true, "model": resource["board-name"], "version": resource["version"], "checks": checks, "protocol": protocolName(c)})
}

func restConnectionError(err error) string {
	if errors.Is(err, errTransportAuth) {
		return "Autenticação RouterOS recusada."
	}
	if errors.Is(err, errSSHIdentity) {
		return "Fingerprint SSH divergente. Verifique por um canal confiável."
	}
	if errors.Is(err, errTransportRead) {
		return "Leitura recusada ou não suportada pelo RouterOS."
	}
	if errors.Is(err, errTransportTLS) {
		return "Identidade TLS não confirmada. Confira certificado e CA."
	}
	if errors.Is(err, errTransportProtocol) {
		return "Resposta inválida do protocolo RouterOS."
	}
	var h routerHTTPError
	if errors.As(err, &h) {
		if int(h) == 401 {
			return "Credencial REST recusada (HTTP 401)."
		}
		if int(h) == 403 {
			return "Permissão REST insuficiente (HTTP 403)."
		}
		return fmt.Sprintf("RouterOS respondeu HTTP %d.", int(h))
	}
	if errors.Is(err, errPrivateDNS) {
		return "O hostname resolve para destino público. Informe o IP privado de conexão ou configure DNS interno."
	}
	if errors.Is(err, errRESTDNS) {
		return "Não foi possível resolver o hostname REST. Confira DNS ou informe o IP privado de conexão."
	}
	if errors.Is(err, errRESTTCP) {
		return "Falha TCP na porta selecionada. Confira rota, serviço e firewall."
	}
	var cert *tls.CertificateVerificationError
	if errors.As(err, &cert) {
		return "Certificado HTTPS não confiável ou nome incompatível; confira CA e hostname."
	}
	return "Conexão REST HTTPS indisponível; confira DNS, porta, rede e certificado."
}
